use std::collections::BTreeMap;
use std::sync::Arc;

use gpui::{
    AnyElement, App, Context, EventEmitter, IntoElement, ParentElement, Render, RenderImage,
    Styled, WeakEntity, Window, canvas, div,
};
use panehost::{FrozenPage, Ticket};

use crate::panes::strip::frozen::page_painted::PagePainted;
use crate::panes::strip::frozen::page_picture::{paint_page, render_image};

#[derive(Default)]
pub(crate) struct FrozenLayer {
    pages: Vec<FrozenPage>,
    images: BTreeMap<Ticket, Arc<RenderImage>>,
    released: Vec<Arc<RenderImage>>,
}

impl EventEmitter<PagePainted> for FrozenLayer {}

impl FrozenLayer {
    pub(crate) fn show(
        &mut self,
        pages: Vec<FrozenPage>,
        cx: &mut Context<'_, Self>,
    ) {
        if pages == self.pages {
            return;
        }
        let kept = |ticket: &Ticket| pages.iter().any(|page| page.ticket == *ticket);
        let gone: Vec<Ticket> = self
            .images
            .keys()
            .filter(|ticket| !kept(ticket))
            .copied()
            .collect();
        self.released
            .extend(gone.iter().filter_map(|ticket| self.images.remove(ticket)));
        let fresh: Vec<&FrozenPage> = pages
            .iter()
            .filter(|page| !self.images.contains_key(&page.ticket))
            .collect();
        let drawn = fresh
            .into_iter()
            .filter_map(|page| Some((page.ticket, render_image(&page.shot)?)));
        self.images.extend(drawn.collect::<Vec<_>>());
        self.pages = pages;
        cx.notify();
    }

    fn release(
        &mut self,
        window: &mut Window,
    ) {
        let dropped = self
            .released
            .drain(..)
            .map(|image| window.drop_image(image));
        let failed = dropped.filter_map(Result::err).last();
        if let Some(error) = failed {
            tracing::debug!(%error, "a thawed page's picture was already gone");
        }
    }

    fn page(
        &self,
        page: &FrozenPage,
    ) -> Option<AnyElement> {
        let image = Arc::clone(self.images.get(&page.ticket)?);
        let drawn = page.clone();
        let picture = canvas(
            |_, _, _| {},
            move |_, (), window, _| {
                paint_page(&drawn, &image, window);
            },
        );
        let layer = div().absolute().size_full().opacity(page.at.opacity);
        Some(
            layer
                .child(picture.absolute().size_full())
                .into_any_element(),
        )
    }

    fn ask_when_shown(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let drawn = self
            .pages
            .iter()
            .filter(|page| !page.settled && self.images.contains_key(&page.ticket));
        let painted: Vec<PagePainted> = drawn
            .map(|page| PagePainted {
                pane: page.at.pane.clone(),
                ticket: page.ticket,
            })
            .collect();
        if painted.is_empty() {
            return;
        }
        let layer = cx.entity().downgrade();
        window.on_next_frame(move |_, cx| tell_painted(&layer, painted, cx));
    }
}

fn tell_painted(
    layer: &WeakEntity<FrozenLayer>,
    painted: Vec<PagePainted>,
    cx: &mut App,
) {
    let told = layer.update(cx, |_, cx| emit_all(painted, cx));
    if let Err(error) = told {
        tracing::debug!(%error, "the frozen pages went before their frame");
    }
}

fn emit_all(
    painted: Vec<PagePainted>,
    cx: &mut Context<'_, FrozenLayer>,
) {
    for done in painted {
        cx.emit(done);
    }
}

impl Render for FrozenLayer {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.release(window);
        self.ask_when_shown(window, cx);
        let pages = self.pages.iter().filter_map(|page| self.page(page));
        div()
            .absolute()
            .inset_0()
            .children(pages.collect::<Vec<_>>())
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::TestAppContext;

    use super::*;
    use crate::system::test_support::{covered_chat, shell_rig};

    fn heard(
        painted: Painted,
        cx: &mut TestAppContext,
    ) -> Vec<PagePainted> {
        let mut rig = shell_rig();
        let chat = covered_chat(&mut rig);
        if painted == Painted::Already {
            let ticket = rig.shell.frozen_pages()[0].ticket;
            rig.shell.page_painted(&chat, ticket);
        }
        let pages = rig.shell.frozen_pages();
        let (layer, window) = cx.add_window_view(|_, _| FrozenLayer::default());
        let told = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&told);
        let record = move |_, painted: &PagePainted, _: &mut App| {
            sink.borrow_mut().push(painted.clone());
        };
        window.update(|_, cx| cx.subscribe(&layer, record).detach());
        layer.update(window, |layer, cx| layer.show(pages, cx));
        window.run_until_parked();
        window.update(|window, cx| {
            window.draw(cx).clear(cx);
            window.simulate_next_frame(cx);
        });
        told.take()
    }

    #[derive(Clone, Copy, PartialEq, Eq)]
    enum Painted {
        Already,
        NotYet,
    }

    #[gpui::test]
    fn only_a_picture_still_waiting_says_it_is_on_screen_once_its_frame_is_drawn(
        cx: &mut TestAppContext
    ) {
        let told = heard(Painted::NotYet, cx);
        let chat = told.first().map(|painted| painted.pane.clone());
        assert!(chat.is_some(), "the painting page answers");
        let all_its_own = told
            .iter()
            .all(|painted| Some(&painted.pane) == chat.as_ref());
        assert!(all_its_own, "{told:?}");
        assert!(
            heard(Painted::Already, cx).is_empty(),
            "a settled page says nothing"
        );
    }
}
