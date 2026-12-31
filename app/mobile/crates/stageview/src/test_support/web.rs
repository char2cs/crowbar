use std::rc::Rc;
use std::sync::Arc;

use gpui::{App, AppContext as _};
use webview::{
    Bounds, Call, Config, Host, Kind, MockPlatform, ParentWindow, Placement, Touches, Visibility,
};

use crate::page::body::Body;
use crate::page::filling::Filling;
use crate::test_support::opened::named;
use crate::web::web_frame::WebFrame;
use crate::web::web_page::WebPage;

pub(crate) struct Web {
    pub(crate) mock: Rc<MockPlatform>,
    pub(crate) frame: Rc<dyn WebFrame>,
}

pub(crate) fn web() -> Web {
    let mock = Rc::new(MockPlatform::default());
    let bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 1.0,
        height: 1.0,
    };
    let config = Config {
        url: "crowbar://local/page".into(),
        bounds,
        kind: Kind::Core,
        visibility: Visibility::Hidden,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|_| {}),
        on_page: None,
    };
    let host = Host::with_platform(Rc::clone(&mock) as Rc<_>);
    let page = host.create_in(ParentWindow::UiKit(1), config).unwrap();
    Web {
        mock,
        frame: Rc::new(page),
    }
}

impl Web {
    pub(crate) fn filling(
        &self,
        cx: &mut App,
    ) -> Filling {
        let page = cx.new(|_| WebPage::new(Rc::clone(&self.frame)));
        Filling {
            body: Body::Web(page),
            ..named("A thread")
        }
    }

    pub(crate) fn placement(&self) -> Option<Placement> {
        let calls = self.mock.calls().into_iter().rev();
        calls.into_iter().find_map(|call| match call {
            Call::Place { placement, .. } | Call::PlaceWithKeyboard { placement, .. } => {
                Some(placement)
            },
            _ => None,
        })
    }

    pub(crate) fn visibilities(&self) -> Vec<Visibility> {
        let calls = self.mock.calls().into_iter();
        let said = calls.filter_map(|call| match call {
            Call::SetVisibility { visibility, .. } => Some(visibility),
            _ => None,
        });
        said.collect()
    }

    pub(crate) fn touches(&self) -> Vec<Touches> {
        let calls = self.mock.calls().into_iter();
        let said = calls.filter_map(|call| match call {
            Call::SetTouches { touches, .. } => Some(touches),
            _ => None,
        });
        said.collect()
    }

    pub(crate) fn shades(&self) -> Vec<f32> {
        let calls = self.mock.calls().into_iter();
        let said = calls.filter_map(|call| match call {
            Call::Darken { amount, .. } => Some(amount),
            _ => None,
        });
        said.collect()
    }
}
