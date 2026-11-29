use std::ops::Range;
use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, Div, ElementId, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px, uniform_list,
};
use sidebar::{Command, HitKind, HitTarget, SearchHit};
use ui::{Icon, IconName, Palette, Surface, Theme};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::column::space_list::host_note::note;
use crate::column::space_list::space_name::two_lines;
use crate::panels::row_shell;
use crate::sidebar::{ICON_SMALL, Sidebar};

const KIND_BOX: f32 = 14.0;
const NO_MATCHES: &str = "No matches.";

fn kind_icon(kind: HitKind) -> Option<IconName> {
    match kind {
        HitKind::Repository => Some(IconName::Folder),
        HitKind::Locked => Some(IconName::GitBranch),
        HitKind::Thread | HitKind::Branch => None,
    }
}

fn kind_box(
    icon: IconName,
    palette: &Palette,
) -> Div {
    div()
        .flex()
        .flex_none()
        .justify_center()
        .w(px(KIND_BOX))
        .child(
            Icon::new(icon)
                .size(ICON_SMALL)
                .color(palette.muted_foreground()),
        )
}

fn mark_box(
    hit: &SearchHit,
    palette: &Palette,
) -> Div {
    let selector = format!("space-hit-mark-{}", hit.row.as_str());
    div()
        .debug_selector(move || selector)
        .flex_none()
        .child(mark_view(&hit.mark, px(SPACE_TILE), palette))
}

fn no_matches(cx: &App) -> AnyElement {
    let muted = Theme::of(cx).palette(Surface::Chrome).muted_foreground();
    note(NO_MATCHES, muted)
        .debug_selector(|| "space-list-no-matches".into())
        .into_any_element()
}

impl Sidebar {
    pub(super) fn hit_list(
        hits: Rc<[SearchHit]>,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        if hits.is_empty() {
            return no_matches(cx);
        }
        let count = hits.len();
        let rows = cx.processor(move |_, range: Range<usize>, _, cx| {
            let shown = range.filter_map(|at| Some((at, hits.get(at)?)));
            shown.map(|hit| Self::hit_row(hit, cx)).collect::<Vec<_>>()
        });
        uniform_list("space-hits", count, rows)
            .flex_1()
            .min_h_0()
            .into_any_element()
    }

    fn hit_row(
        (at, hit): (usize, &SearchHit),
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let theme = *Theme::of(cx);
        let palette = &theme.palette(Surface::Chrome);
        let hover = palette.sidebar_tab_hover();
        let icon = kind_icon(hit.kind);
        let mark = icon.map(|_| mark_box(hit, palette));
        let title = (hit.title.clone(), hit.detail.clone());
        let selector = format!("space-hit-{}", hit.row.as_str());
        let picked = hit.clone();
        let row = row_shell(ElementId::from(("space-hit", at)), 0, palette)
            .debug_selector(move || selector)
            .flex_none()
            .cursor_pointer()
            .hover(move |style| style.bg(hover))
            .children(mark)
            .child(two_lines(
                title,
                (theme.mono_family(), palette.muted_foreground()),
            ))
            .children(icon.map(|icon| kind_box(icon, palette)))
            .on_click(cx.listener(move |this, _, _, cx| this.pick_hit(&picked, cx)));
        div()
            .flex()
            .flex_col()
            .w_full()
            .child(row)
            .into_any_element()
    }

    fn pick_hit(
        &mut self,
        hit: &SearchHit,
        cx: &mut Context<'_, Self>,
    ) {
        self.close_space_list(cx);
        let elsewhere = self.data.shown_host().as_ref() != Some(&hit.host);
        if elsewhere && !self.send_checked(Command::SelectHost(hit.host.clone()), cx) {
            return;
        }
        self.space = None;
        self.slide.snap_to(hit.project.clone());
        if !self.send_checked(Command::SelectProject(hit.project.clone()), cx) {
            return;
        }
        match &hit.target {
            HitTarget::Opens => self.send(Command::OpenRow(hit.row.clone()), cx),
            HitTarget::Unfolds(rows) => {
                self.tree.unfold(rows);
                self.changed(cx);
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{ScrollDelta, ScrollEvent};
    use sidebar::{HitKind, HostId, SearchSource as _, SearchSpace};
    use ui::IconName;

    const MANY: usize = 500;

    use super::kind_icon;
    use crate::sidebar::ROW_MARGIN_X;
    use crate::test_support::prelude::*;
    use crate::test_support::{press, shown};

    fn on_another_host() -> SearchSpace {
        let data = DemoShell::rich();
        let mut space = data.search_spaces().remove(0);
        let devbox = HostId::from("devbox");
        let hosts = sidebar::HostChoice::hosts(&data);
        space.host = hosts
            .into_iter()
            .find(|host| host.id == devbox)
            .expect("devbox");
        space.project.id = ProjectId::from("far");
        space.project.host = devbox;
        space.rows.retain(|row| row.id == RowId::from("chat"));
        space.rows[0].id = RowId::from("far-thread");
        space.rows[0].label = "faraway".into();
        space
    }

    #[test]
    fn only_repositories_and_locked_branches_have_an_icon() {
        let cases = [
            (HitKind::Repository, Some(IconName::Folder)),
            (HitKind::Locked, Some(IconName::GitBranch)),
            (HitKind::Thread, None),
            (HitKind::Branch, None),
        ];
        for (kind, icon) in cases {
            assert_eq!(kind_icon(kind), icon, "{kind:?}");
        }
    }

    #[gpui::test]
    fn a_thread_hit_has_no_mark_and_a_repository_keeps_its_own(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(on_another_host());
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("faraway");
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-far-thread").is_some());
        assert_eq!(cx.debug_bounds("space-hit-mark-far-thread"), None);
        press(cx, "space-button");
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("demo");
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-mark-demo").is_some());
    }

    #[gpui::test]
    fn picking_a_thread_on_another_host_selects_it_in_order(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(on_another_host());
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("faraway");
        cx.run_until_parked();
        press(cx, "space-hit-far-thread");
        let wanted = vec![
            Command::SelectHost(HostId::from("devbox")),
            Command::SelectProject(ProjectId::from("far")),
            Command::OpenRow(RowId::from("far-thread")),
        ];
        assert_eq!(recorder.sent(), wanted);
        assert_eq!(shown(cx), (false, true));
    }

    #[gpui::test]
    fn a_refused_host_leaves_the_rest_unsent(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(on_another_host());
        let devbox = Command::SelectHost(HostId::from("devbox"));
        recorder.refuse(devbox.clone(), "devbox is down");
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("faraway");
        cx.run_until_parked();
        press(cx, "space-hit-far-thread");
        assert_eq!(recorder.sent(), vec![devbox]);
    }

    fn hundreds_of_threads() -> SearchSpace {
        let mut space = DemoShell::rich().search_spaces().remove(0);
        let template = space.rows.iter().find(|row| row.id == RowId::from("chat"));
        let template = template.expect("a chat row").clone();
        space.rows = (0..MANY)
            .map(|at| {
                let mut row = template.clone();
                row.id = RowId::from(format!("many-{at}").as_str());
                row.depth = 0;
                row.label = format!("needle {at}");
                row
            })
            .collect();
        space
    }

    #[gpui::test]
    fn only_the_hits_in_view_are_built(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(hundreds_of_threads());
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("needle");
        cx.run_until_parked();
        let first = cx.debug_bounds("space-hit-many-0").expect("the first hit");
        let second = cx.debug_bounds("space-hit-many-1").expect("the second");
        assert_eq!(second.top() - first.top(), px(40.0), "a row is 40px");
        let list = cx.debug_bounds("space-list").expect("the list");
        let inset = px(ROW_MARGIN_X);
        assert_eq!(first.left() - list.left(), inset, "inset as every row");
        assert_eq!(list.right() - first.right(), inset);
        assert!(cx.debug_bounds("space-hit-many-499").is_none());
        cx.simulate_event(ScrollEvent {
            position: first.center(),
            delta: ScrollDelta::Pixels(point(px(0.0), px(-100_000.0))),
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-many-499").is_some(), "scrolled");
    }

    #[gpui::test]
    fn picking_a_repository_only_selects_its_space(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("demo");
        cx.run_until_parked();
        press(cx, "space-hit-demo");
        let picked = Command::SelectProject(ProjectId::from("inv"));
        assert_eq!(recorder.sent(), vec![picked]);
        assert_eq!(shown(cx), (false, true));
    }

    #[gpui::test]
    fn picking_a_locked_branch_unfolds_to_it_and_opens_nothing(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, cx| {
            this.toggle_fold(&RowId::from("demo"), cx);
            this.toggle_fold(&RowId::from("main"), cx);
        });
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("main");
        cx.run_until_parked();
        press(cx, "space-hit-main");
        let picked = Command::SelectProject(ProjectId::from("inv"));
        assert_eq!(recorder.sent(), vec![picked]);
        let folded = sidebar.read_with(cx, |this, _| this.tree.folded().count());
        assert_eq!(folded, 0);
    }
}
