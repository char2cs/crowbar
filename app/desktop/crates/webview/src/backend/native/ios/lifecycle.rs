use std::cell::RefCell;
use std::rc::{Rc, Weak};
use std::sync::Arc;

use objc2::MainThreadMarker;
use platform::{OnPress, OnWindow, PageAsks, PageFrame, UikitParent};
use wry::{WebViewBuilder, WebViewBuilderExtDarwin as _, WebViewBuilderExtIos as _};

use crate::backend::native::ios::page::page_life::PageLife;
use crate::backend::native::ios::page::{Page, place_of};
use crate::backend::native::ios::uikit_platform::{Pages, UikitPlatform};
use crate::backend::native::kind_builder::builder_for;
use crate::backend::native::wry_builder::common_attributes;
use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
use crate::backend::view_driver::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::hosted_page::view::{
    Color, Config, Id, Kind, PageEvent, PageHandler, ParentWindow, Placement,
};

const PAGE_SCALE: &str = include_str!("page_scale.js");
const CLEAR: Color = Color {
    red: 0,
    green: 0,
    blue: 0,
    alpha: 0,
};

fn uikit_address(parent: ParentWindow) -> Result<usize> {
    let ParentWindow::UiKit(address) = parent else {
        return Err(Error::UnsupportedParent("an iOS host needs a UIKit window"));
    };
    Ok(address)
}

fn shown_view(
    address: usize,
    main_thread: MainThreadMarker,
) -> Result<UikitParent> {
    UikitParent::find(address, main_thread)
        .ok_or(Error::UnsupportedParent("no open window shows that UIView"))
}

const fn is_own_page(kind: &Kind) -> bool {
    !matches!(kind, Kind::Browser)
}

const fn stands_still(kind: &Kind) -> bool {
    matches!(kind, Kind::Core)
}

fn clear_unless_colored(config: Config) -> Config {
    let clear = is_own_page(&config.kind).then_some(CLEAR);
    Config {
        background: config.background.or(clear),
        ..config
    }
}

fn as_a_part_of_the_app<'a>(
    builder: WebViewBuilder<'a>,
    kind: &Kind,
) -> WebViewBuilder<'a> {
    let builder = builder
        .with_autoplay(false)
        .with_allow_link_preview(false)
        .with_input_accessory_view_builder(|_| None);
    if is_own_page(kind) {
        return builder.with_initialization_script(PAGE_SCALE);
    }
    builder
}

fn end(
    pages: &Weak<<Pages as std::ops::Deref>::Target>,
    id: Id,
    asked: Option<&PageHandler>,
) {
    let page = pages.upgrade().and_then(|pages| {
        let pages = pages.borrow();
        pages.get(&id).cloned()
    });
    let Some(page) = page else {
        return;
    };
    tracing::info!(view = %id, "iOS ended a page");
    page.life.end();
    if let Some(asked) = asked {
        asked(PageEvent::Ended);
    }
    if let Err(error) = page.load_when_due() {
        tracing::warn!(%error, view = %id, "a page that iOS ended could not be loaded again");
    }
}

fn follow(
    life: &PageLife,
    event: &PageEvent,
) {
    if matches!(event, PageEvent::Loaded(_)) {
        life.loaded();
    }
}

fn following_loads(
    config: Config,
    life: &Arc<PageLife>,
) -> Config {
    let life = Arc::clone(life);
    let asked = config.on_page;
    let on_page: PageHandler = Arc::new(move |event| {
        follow(&life, &event);
        asked.as_ref().is_none_or(|asked| asked(event))
    });
    Config {
        on_page: Some(on_page),
        ..config
    }
}

fn hearing_asks(
    config: &Config,
    frame: &PageFrame,
) -> Option<PageAsks> {
    if is_own_page(&config.kind) {
        return None;
    }
    let pressed = config.on_page.clone()?;
    let asked = Arc::clone(&pressed);
    let on_press = OnPress::new(move || {
        pressed(PageEvent::Pressed);
    });
    let on_window = OnWindow::new(move |url| {
        asked(PageEvent::NewWindow(url));
    });
    PageAsks::of(frame, on_press, on_window)
}

impl ViewLifecycle for UikitPlatform {
    fn create(
        &self,
        id: Id,
        parent: ParentWindow,
        config: Config,
    ) -> Result<()> {
        let address = uikit_address(parent)?;
        let main_thread = MainThreadMarker::new().ok_or(Error::NotMainThread)?;
        let parent = shown_view(address, main_thread)?;
        let life = Arc::new(PageLife::begun());
        let config = following_loads(clear_unless_colored(config), &life);
        let frame = PageFrame::within(&parent, main_thread);
        frame.place(place_of(Placement::whole(config.bounds)));
        let builder = builder_for((&self.scheme, &self.protocol), &config);
        let pages = Rc::downgrade(&self.pages);
        let id_text = id.to_string();
        let asked = config.on_page.clone();
        let view =
            as_a_part_of_the_app(common_attributes(builder, &id_text, &config), &config.kind)
                .with_on_web_content_process_terminate_handler(move || {
                    end(&pages, id, asked.as_ref());
                })
                .build_as_child(&frame)?;
        frame.make_room_alone();
        if stands_still(&config.kind) {
            frame.hold_page_still();
        }
        let asks = hearing_asks(&config, &frame);
        let page = Page {
            view,
            _asks: asks,
            frame,
            kind: config.kind,
            life,
            address: RefCell::default(),
        };
        page.hold(config.visibility);
        self.pages.borrow_mut().insert(id, Rc::new(page));
        self.last_parent.set(Some(address));
        Ok(())
    }

    fn destroy(
        &self,
        id: Id,
    ) -> Result<()> {
        let page = self.pages.borrow_mut().remove(&id);
        page.map(drop).ok_or(Error::UnknownWebView(id))
    }
}

impl ViewParent for UikitPlatform {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()> {
        let address = uikit_address(parent)?;
        let main_thread = MainThreadMarker::new().ok_or(Error::NotMainThread)?;
        let view = shown_view(address, main_thread)?;
        self.page(id)?.frame.move_into(&view);
        self.last_parent.set(Some(address));
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use protocol::{ExtensionId, HostId};

    use super::*;
    use crate::backend::native::ios::test_support::hidden_page;

    #[test]
    fn only_a_uikit_window_can_be_a_parent() {
        assert!(matches!(uikit_address(ParentWindow::UiKit(7)), Ok(7)));
        let refused = uikit_address(ParentWindow::AppKit(7));
        assert!(matches!(refused, Err(Error::UnsupportedParent(_))));
    }

    #[test]
    fn a_core_page_stands_still_and_every_other_page_scrolls() {
        let extension = Kind::Extension {
            scheme: "extension".into(),
            host: HostId::new("local").unwrap(),
            extension: ExtensionId::new("notes").unwrap(),
            install: "a1".into(),
        };
        let cases = [
            (Kind::Core, true, true),
            (extension, true, false),
            (Kind::Browser, false, false),
        ];
        for (kind, own, still) in cases {
            assert_eq!((is_own_page(&kind), stands_still(&kind)), (own, still));
        }
    }

    #[test]
    fn a_page_s_loads_are_followed_and_still_told() {
        let told = Arc::new(Mutex::new(Vec::new()));
        let log = Arc::clone(&told);
        let on_page: PageHandler = Arc::new(move |event| {
            log.lock().unwrap().push(event);
            false
        });
        let life = Arc::new(PageLife::begun());
        let config = following_loads(hidden_page(Some(on_page)), &life);
        let event = PageEvent::Loaded("crowbar://local/".into());
        life.show();
        assert!(
            !config.on_page.unwrap()(event.clone()),
            "the asker's answer"
        );
        assert_eq!(*told.lock().unwrap(), [event]);
        life.end();
        assert!(life.is_due(), "it was whole and is seen");
    }
}
