use gpui::{
    AnyElement, Context, ElementId, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{Command, HitKind, HitTarget, SearchHit};
use ui::{Icon, IconName, Surface, Theme};

use crate::column::mark_view::{SPACE_TILE, mark_view};
use crate::column::space_list::space_name::two_lines;
use crate::panels::row_shell;
use crate::sidebar::{ICON_SMALL, Sidebar, TEXT_SMALL};

const KIND_BOX: f32 = 14.0;
const KIND_ALPHA: f32 = 0.55;
const NOTE_ALPHA: f32 = 0.7;
const NOTE_MARGIN_X: f32 = 12.0;
const NOTE_TOP: f32 = 12.0;
const NOTE_BOTTOM: f32 = 2.0;
const NO_MATCHES: &str = "No matches.";

fn kind_icon(kind: HitKind) -> IconName {
    match kind {
        HitKind::Repository => IconName::Folder,
        HitKind::Thread => IconName::ChatsCircle,
        HitKind::Branch => IconName::GitBranch,
    }
}

fn no_matches() -> AnyElement {
    div()
        .debug_selector(|| "space-list-no-matches".into())
        .flex_none()
        .mx(px(NOTE_MARGIN_X))
        .mt(px(NOTE_TOP))
        .mb(px(NOTE_BOTTOM))
        .text_size(TEXT_SMALL)
        .opacity(NOTE_ALPHA)
        .child(NO_MATCHES)
        .into_any_element()
}

impl Sidebar {
    pub(super) fn hit_rows(
        hits: &[SearchHit],
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        if hits.is_empty() {
            return vec![no_matches()];
        }
        let numbered = hits.iter().enumerate();
        numbered.map(|hit| Self::hit_row(hit, cx)).collect()
    }

    fn hit_row(
        (at, hit): (usize, &SearchHit),
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let theme = *Theme::of(cx);
        let palette = &theme.palette(Surface::Chrome);
        let hover = palette.sidebar_tab_hover();
        let kind = div()
            .flex()
            .flex_none()
            .justify_center()
            .w(px(KIND_BOX))
            .opacity(KIND_ALPHA)
            .child(Icon::new(kind_icon(hit.kind)).size(ICON_SMALL));
        let title = (hit.title.clone(), hit.detail.clone());
        let selector = format!("space-hit-{}", hit.row.as_str());
        let picked = hit.clone();
        row_shell(ElementId::from(("space-hit", at)), 0, palette)
            .debug_selector(move || selector)
            .flex_none()
            .cursor_pointer()
            .hover(move |style| style.bg(hover))
            .child(mark_view(&hit.mark, px(SPACE_TILE), palette))
            .child(two_lines(title, theme.mono_family()))
            .child(kind)
            .on_click(cx.listener(move |this, _, _, cx| this.pick_hit(&picked, cx)))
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
    use sidebar::{HitKind, HostId, SearchSource as _, SearchSpace};
    use ui::IconName;

    use super::kind_icon;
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
    fn each_kind_of_hit_has_its_own_icon() {
        let cases = [
            (HitKind::Repository, IconName::Folder),
            (HitKind::Thread, IconName::ChatsCircle),
            (HitKind::Branch, IconName::GitBranch),
        ];
        for (kind, icon) in cases {
            assert_eq!(kind_icon(kind), icon, "{kind:?}");
        }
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
