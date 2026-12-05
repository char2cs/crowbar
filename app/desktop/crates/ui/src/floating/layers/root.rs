use gpui::{
    AnyElement, App, Context, Entity, IntoElement, ParentElement, Render, Styled, Subscription,
    WeakEntity, Window, canvas, div,
};
use raw_window_handle::RawWindowHandle;

use crate::WindowActivity;
use crate::floating::layers::float_host::FloatHost;
use crate::floating::layers::owner::Owner;
use crate::floating::layers::painted::Painted;
use crate::floating::layers::registry::{Registry, raw_handle};
use crate::floating::portal::layer::Layer;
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

    // PLATFORM: linux the pop-up window stays above other applications, so it shows nothing while they are active.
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
            .text_color(Theme::of(cx).ink())
            .child(crate::hear())
            .children(layers)
            .child(after)
    }
}

opaque_debug!(Root);

// The host moves the native frame inside an App update, where gpui drops the
// platform's resize and scale callbacks; without this a pop-up born on another
// display keeps that display's scale and paints magnified.
pub(crate) fn covered(
    host: &dyn FloatHost,
    owner: RawWindowHandle,
    window: &mut Window,
    cx: &mut App,
) {
    if let Some(float) = raw_handle(window) {
        host.cover(float, owner);
    }
    window.bounds_changed(cx);
}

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

    use crate::foundation::Theme;
    use crate::foundation::{Icon, IconName};
    use crate::test_support::floats::{floated, toggled, windows};
    use crate::test_support::probe::{inks, open_floating, settle};
    use crate::testing::newest_window;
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
    fn a_covered_pop_up_window_paints_at_its_platform_window_s_scale(cx: &mut TestAppContext) {
        let window = cx.add_empty_window();
        let platform = window.update(|window, _| window.scale_factor());
        let painted = window.update(|window, cx| {
            window.set_scale_factor(platform / 2.0);
            let owner = raw_window_handle::AppKitWindowHandle::new(std::ptr::NonNull::dangling());
            super::covered(&(), owner.into(), window, cx);
            window.scale_factor()
        });
        assert_eq!(
            painted, platform,
            "not the scale of the display it was born on"
        );
    }

    #[gpui::test]
    fn what_names_no_colour_in_a_pop_up_window_takes_the_theme_s_ink(cx: &mut TestAppContext) {
        let mut owner = open_floating(cx, |_, _| {
            Portal::window("p", |_, _| Icon::new(IconName::Plus))
        });
        let mut top = newest_window(&mut owner);
        let ink = top.update(|_, cx| Theme::of(cx).ink());
        assert_eq!(inks(&mut top), [ink]);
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
