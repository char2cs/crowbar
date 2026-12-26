use gpui::{
    AnyElement, App, Context, Entity, IntoElement, ParentElement, Render, Styled, Subscription,
    WeakEntity, Window, canvas, div,
};
use raw_window_handle::RawWindowHandle;

use crate::display::floating::layers::host::painted::Painted;
use crate::display::floating::layers::owner::Owner;
use crate::display::floating::layers::registry::{Registry, covered, raw_handle};
use crate::display::floating::portal::layer::Layer;
use crate::foundation::WindowActivity;
use crate::foundation::{Theme, opaque_debug};

pub(crate) struct Root {
    owner: Entity<Owner>,
    raw: Option<RawWindowHandle>,
    _watching: Vec<Subscription>,
}

impl Root {
    pub(crate) fn new(
        owner: Entity<Owner>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let id = window.window_handle().window_id();
        Theme::follow(id, owner.read(cx).window().window_id(), cx);
        Registry::start_frame(id, cx);
        cx.on_release(move |_, cx| Registry::forget_float(id, cx))
            .detach();
        let watching = vec![
            cx.observe(&owner, |root, _, cx| root.redraw(cx)),
            cx.observe_global::<WindowActivity>(Self::redraw),
        ];
        let raw = raw_handle(window);
        let below = owner.read(cx).raw();
        if let (Some(host), Some(raw), Some(below)) = (Registry::host(cx), raw, below) {
            covered(&*host, below, window, cx);
            host.shape(raw, &[], &[]);
        }
        Self {
            owner,
            raw,
            _watching: watching,
        }
    }

    fn redraw(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let (Some(host), Some(raw)) = (Registry::host(cx), self.raw) {
            host.wake(raw);
        }
        cx.notify();
    }

    fn settle(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) {
        let (Some(host), Some(raw)) = (Registry::host(cx), self.raw) else {
            return;
        };
        let painted = self.shape(window, cx);
        host.shape(raw, &painted.seen, &painted.hit);
    }

    fn shape(
        &self,
        window: &Window,
        cx: &mut App,
    ) -> Painted {
        if cfg!(target_os = "linux") && !self.app_active(window, cx) {
            return Painted::default();
        }
        Registry::painted(window.window_handle().window_id(), cx)
    }

    fn app_active(
        &self,
        window: &Window,
        cx: &mut App,
    ) -> bool {
        let owner = self.owner.read(cx).window();
        let owner_active = owner
            .update(cx, |_, window, cx| WindowActivity::of(window, cx))
            .unwrap_or_default();
        owner_active || WindowActivity::of(window, cx)
    }
}

impl Render for Root {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        window.set_rem_size(Theme::of(window, cx).rem_size());
        Registry::start_frame(window.window_handle().window_id(), cx);
        let shown: Vec<Layer> = self.owner.read(cx).shown().cloned().collect();
        let layers: Vec<AnyElement> = shown.iter().map(|layer| layer.paint(window, cx)).collect();
        let this = cx.weak_entity();
        let after = canvas(
            |_, _, _| {},
            move |_, (), window, cx| painted(&this, window, cx),
        );
        div()
            .size_full()
            .relative()
            .text_color(Theme::of(window, cx).ink())
            .child(crate::hear())
            .children(layers)
            .child(after)
    }
}

opaque_debug!(Root);

fn painted(
    this: &WeakEntity<Root>,
    window: &mut Window,
    cx: &mut App,
) {
    let this = this.clone();
    window.defer(cx, move |window, cx| {
        this.update(cx, |root, cx| root.settle(window, cx))
            .unwrap_or_else(|error| tracing::debug!(%error, "the pop-up window closed first"));
    });
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::foundation::{Appearance, Icon, IconName, SpaceLook, SpaceTint, Theme};
    use crate::testing::newest_window;
    use crate::testing::test_support::floats::{floated, toggled, windows};
    use crate::testing::test_support::probe::{inks, open_floating, settle};
    use crate::{Float, Portal};

    #[gpui::test]
    fn a_pop_up_window_shows_its_cards_while_its_owner_s_keyboard_is_in_a_child_window(
        cx: &mut TestAppContext
    ) {
        let mut owner = open_floating(cx, |_, _| {
            Portal::here("p", |_, _| crate::Shaped::solid(floated(), gpui::px(4.0)))
        });
        let mut top = newest_window(&mut owner);
        owner.deactivate_window();
        top.deactivate_window();
        let id = owner.update(|window, _| window.window_handle().window_id());
        owner.update(|_, cx| crate::WindowActivity::gained(id, cx));
        settle(&mut owner);
        let painted = top.update(|window, cx| {
            let root = window.root::<super::Root>().flatten();
            root.map(|root| root.update(cx, |root, cx| root.shape(window, cx)))
        });
        let (seen, hit) = painted.map_or((0, 0), |p| (p.seen.len(), p.hit.len()));
        assert_eq!(
            (seen, hit),
            (1, 1),
            "the toast stays seen and takes the pointer"
        );
    }

    #[gpui::test]
    fn a_pop_up_window_empties_while_its_app_is_inactive_only_where_it_floats_above_other_apps(
        cx: &mut TestAppContext
    ) {
        let mut owner = open_floating(cx, |_, _| {
            Portal::here("p", |_, _| crate::Shaped::solid(floated(), gpui::px(4.0)))
        });
        let mut top = newest_window(&mut owner);
        owner.deactivate_window();
        top.deactivate_window();
        settle(&mut owner);
        let painted = top.update(|window, cx| {
            let root = window.root::<super::Root>().flatten();
            root.map(|root| root.update(cx, |root, cx| root.shape(window, cx)))
        });
        let cards = painted.map_or((0, 0), |p| (p.seen.len(), p.hit.len()));
        let shown = usize::from(!cfg!(target_os = "linux"));
        assert_eq!(cards, (shown, shown), "linux floats above other apps");
    }

    #[gpui::test]
    fn what_names_no_colour_in_a_pop_up_window_takes_the_theme_s_ink(cx: &mut TestAppContext) {
        let mut owner = open_floating(cx, |_, _| {
            Portal::window("p", |_, _| Icon::new(IconName::Plus))
        });
        let mut top = newest_window(&mut owner);
        let ink = top.update(|window, cx| Theme::of(window, cx).ink());
        assert_eq!(inks(&mut top), [ink]);
    }

    #[gpui::test]
    fn a_pop_up_window_wears_its_owner_s_space(cx: &mut TestAppContext) {
        let mut owner = open_floating(cx, |_, _| Portal::window("p", |_, _| floated()));
        let mut top = newest_window(&mut owner);
        let id = owner.update(|window, _| window.window_handle().window_id());
        for color in [0x0033_6699, 0x0099_3333] {
            let tint = SpaceTint::of(gpui::rgb(color), Appearance::Dark);
            owner.update(|_, cx| Theme::wear(id, SpaceLook::new(tint), cx));
            let worn = owner.update(|window, cx| Theme::of(window, cx));
            assert_eq!(worn.tint(), Some(tint));
            assert_eq!(top.update(|window, cx| Theme::of(window, cx)), worn);
        }
    }

    #[gpui::test]
    fn a_pop_up_window_stays_open_once_its_last_portal_stops_rendering(cx: &mut TestAppContext) {
        let (shown, mut owner) = toggled(cx, Float::Passive);
        let mut top = newest_window(&mut owner);
        assert!(top.debug_bounds("floated").is_some());
        shown.set(false);
        owner.update(|window, _| window.refresh());
        settle(&mut owner);
        assert_eq!(top.debug_bounds("floated"), None);
        assert_eq!(windows(&mut owner), 2, "kept for the next tooltip");
    }
}
