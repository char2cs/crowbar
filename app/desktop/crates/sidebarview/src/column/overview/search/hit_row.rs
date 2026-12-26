use std::ops::Range;
use std::rc::Rc;
use ui::text_size;

use gpui::{
    AnyElement, Context, Div, ElementId, FontWeight, Hsla, InteractiveElement, IntoElement,
    ParentElement, Stateful, StatefulInteractiveElement, Styled, UniformListScrollHandle, div, px,
    uniform_list,
};
use sidebar::{Activity, HitKind, SearchHit};
use ui::{ClickTarget as _, Icon, IconName, Palette, Surface, Theme};

use crate::column::mark::{SPACE_TILE, mark_view};
use crate::column::overview::host::note;
use crate::panels::{row_shell, row_wash, spinner_of, washed_on_hover};
use crate::sidebar::{ICON_SMALL, Sidebar};

const NAME_SIZE: f32 = 13.0;
const SUB_SIZE: f32 = 10.5;
const SUB_LINE: f32 = 13.0;
const KIND_BOX: f32 = 14.0;
const NO_MATCHES: &str = "No matches.";

fn kind_icon(hit: &SearchHit) -> Option<IconName> {
    match hit.kind {
        HitKind::Root => Some(IconName::Folder),
        HitKind::Folder => hit.lead_icon.as_deref().and_then(IconName::named),
        HitKind::Thread => None,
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

fn column() -> Div {
    div().flex().flex_col().flex_1().min_w_0().overflow_hidden()
}

fn two_lines(
    (name, sub): (String, String),
    (mono, ink): (&'static str, Hsla),
) -> Div {
    let name = div()
        .truncate()
        .text_size(text_size::of(NAME_SIZE))
        .font_weight(FontWeight::MEDIUM)
        .child(name);
    let sub = (!sub.is_empty()).then(|| sub_line(sub, (mono, ink)));
    column().child(name).children(sub)
}

fn sub_line(
    text: String,
    (mono, ink): (&'static str, Hsla),
) -> Div {
    div()
        .truncate()
        .font_family(mono)
        .text_size(text_size::of(SUB_SIZE))
        .line_height(text_size::of(SUB_LINE))
        .font_weight(FontWeight::NORMAL)
        .text_color(ink)
        .child(text)
}

pub(in crate::column::overview) fn no_matches(theme: &Theme) -> AnyElement {
    let muted = theme.palette(Surface::Chrome).muted_foreground();
    note(NO_MATCHES, muted)
        .debug_selector(|| "overview-no-matches".into())
        .into_any_element()
}

fn marked(
    shell: Stateful<Div>,
    (at, chosen): (usize, usize),
    palette: &Palette,
) -> Stateful<Div> {
    if at == chosen {
        return shell.bg(row_wash(palette));
    }
    washed_on_hover(shell, palette)
}

impl Sidebar {
    pub(crate) fn hit_list(
        (hits, chosen): (Rc<[SearchHit]>, usize),
        scroll: &UniformListScrollHandle,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        if hits.is_empty() {
            return None;
        }
        let count = hits.len();
        let rows = cx.processor(move |_, range: Range<usize>, window, cx| {
            let theme = Theme::of(window, cx);
            let shown = range.filter_map(|at| Some((at, hits.get(at)?)));
            shown
                .map(|hit| Self::hit_row(hit, chosen, &theme, cx))
                .collect::<Vec<_>>()
        });
        let list = uniform_list("space-hits", count, rows)
            .track_scroll(scroll)
            .flex_1()
            .min_h_0()
            .into_any_element();
        Some(list)
    }

    pub(in crate::column::overview) fn pick_hit(
        &mut self,
        hit: &SearchHit,
        cx: &mut Context<'_, Self>,
    ) {
        let space = (hit.host.clone(), hit.project.clone());
        let target = Some(hit.target.clone());
        self.pick_row(space, (hit.row.clone(), target), cx);
    }

    fn hit_row(
        listed: (usize, &SearchHit),
        chosen: usize,
        theme: &Theme,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (at, hit) = listed;
        let palette = &theme.palette(Surface::Chrome);
        let icon = kind_icon(hit);
        let mark = icon.map(|_| mark_box(hit, palette));
        let title = (hit.title.clone(), hit.detail.clone());
        let selector = format!("space-hit-{}", hit.row.as_str());
        let picked = hit.clone();
        let working = hit.activity == Activity::Working;
        let spinner = working.then(|| spinner_of(&hit.row, palette));
        let shell = row_shell(ElementId::from(("space-hit", at)), 0, palette);
        let shell = marked(shell, (at, chosen), palette);
        let row = shell
            .debug_selector(move || selector)
            .flex_none()
            .cursor_pointer()
            .children(mark)
            .child(two_lines(
                title,
                (theme.mono_family(), palette.muted_foreground()),
            ))
            .children(spinner)
            .children(icon.map(|icon| kind_box(icon, palette)))
            .click_target()
            .on_click(cx.listener(move |this, _, _, cx| this.pick_hit(&picked, cx)));
        div()
            .flex()
            .flex_col()
            .w_full()
            .child(row)
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{ScrollDelta, ScrollEvent};
    use sidebar::{
        Activity, HitKind, HitTarget, HostId, Mark, Row, RowKind, SearchHit, SearchSource as _,
        SearchSpace,
    };
    use slotview::{Badge, Tone};
    use ui::IconName;

    const MANY: usize = 500;

    use super::kind_icon;
    use crate::sidebar::ROW_MARGIN_X;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn still(cx: &mut gpui::VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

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
        space.rows = vec![Row::new("far-thread", RowKind::Chat, 0, "faraway")];
        space
    }

    fn drawn_by_git() -> SearchSpace {
        let mut space = DemoShell::rich().search_spaces().remove(0);
        let mut root = Row::new("demo", RowKind::Folder, 0, "demo");
        root.owner = Some("git".into());
        root.mark = Some(Mark::Fallback);
        let mut locked = Row::new("main", RowKind::Folder, 1, "main");
        locked.owner = Some("git".into());
        locked.badges = vec![Badge {
            icon: Some("lock".into()),
            text: None,
            tone: Tone::Warning,
            tooltip: None,
            lead: true,
            compact: false,
        }];
        space.rows = vec![root, locked];
        space
    }

    #[test]
    fn only_roots_and_lead_badged_folders_have_an_icon() {
        let hits = DemoShell::rich().search_spaces().remove(0);
        let hit = |kind, lead_icon: Option<&str>| SearchHit {
            kind,
            host: HostId::from("local"),
            project: hits.project.id.clone(),
            row: RowId::from("row"),
            title: "row".into(),
            detail: String::new(),
            mark: Mark::Fallback,
            target: HitTarget::Opens,
            activity: Activity::Idle,
            lead_icon: lead_icon.map(str::to_owned),
        };
        let cases = [
            (hit(HitKind::Root, None), Some(IconName::Folder)),
            (
                hit(HitKind::Folder, Some("lock-fill")),
                Some(IconName::LockFill),
            ),
            (hit(HitKind::Folder, Some("no-such-icon")), None),
            (hit(HitKind::Folder, None), None),
            (hit(HitKind::Thread, Some("lock")), None),
        ];
        for (hit, icon) in cases {
            assert_eq!(kind_icon(&hit), icon, "{:?}", hit.kind);
        }
    }

    #[gpui::test]
    fn a_thread_hit_has_no_mark_and_a_root_keeps_its_own(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(on_another_host());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("faraway");
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-far-thread").is_some());
        assert_eq!(cx.debug_bounds("space-hit-mark-far-thread"), None);
        recorder.also_search(drawn_by_git());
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
        still(cx);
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
        assert!(cx.debug_bounds("space-search").is_none());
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
        space.rows = (0..MANY)
            .map(|at| {
                Row::new(
                    format!("many-{at}"),
                    RowKind::Chat,
                    0,
                    format!("needle {at}"),
                )
            })
            .collect();
        space
    }

    #[gpui::test]
    fn only_the_hits_in_view_are_built(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(hundreds_of_threads());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("needle");
        cx.run_until_parked();
        let first = cx.debug_bounds("space-hit-many-0").expect("the first hit");
        let second = cx.debug_bounds("space-hit-many-1").expect("the second");
        assert_eq!(second.top() - first.top(), px(40.0), "a row is 40px");
        let list = cx.debug_bounds("sidebar-header").expect("the column");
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
    fn arrows_walk_the_hits_and_enter_picks_the_one_reached(cx: &mut TestAppContext) {
        let cases = [
            ("enter", "many-0"),
            ("up enter", "many-0"),
            ("down down up enter", "many-1"),
        ];
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(hundreds_of_threads());
        still(cx);
        for (keys, row) in cases {
            press(cx, "space-button");
            press(cx, "space-search");
            cx.simulate_input("needle");
            cx.simulate_keystrokes(keys);
            cx.run_until_parked();
            let wanted = Command::OpenRow(RowId::from(row));
            assert_eq!(recorder.sent().last(), Some(&wanted), "{keys}");
        }
    }

    #[gpui::test]
    fn typing_on_goes_back_to_the_first_hit(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(hundreds_of_threads());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("needle");
        cx.simulate_keystrokes("down down");
        cx.simulate_input(" 4");
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        let wanted = Command::OpenRow(RowId::from("many-4"));
        assert_eq!(recorder.sent().last(), Some(&wanted));
    }

    #[gpui::test]
    fn walking_past_the_view_scrolls_the_hit_into_it(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(hundreds_of_threads());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("needle");
        for _ in 0..60 {
            cx.simulate_keystrokes("down");
        }
        cx.run_until_parked();
        assert!(cx.debug_bounds("space-hit-many-60").is_some());
    }

    #[gpui::test]
    fn a_working_thread_hit_spins_at_the_right(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        let mut space = on_another_host();
        space.rows[0].activity = Activity::Working;
        recorder.also_search(space);
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("faraway");
        cx.run_until_parked();
        let row = cx.debug_bounds("space-hit-far-thread").expect("the hit");
        let spinner = cx.debug_bounds("row-spinner").expect("spinning");
        assert_eq!(row.right() - spinner.right(), px(7.0));
    }

    #[gpui::test]
    fn picking_a_root_only_selects_its_space(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        recorder.also_search(drawn_by_git());
        still(cx);
        press(cx, "space-button");
        press(cx, "space-search");
        cx.simulate_input("demo");
        cx.run_until_parked();
        press(cx, "space-hit-demo");
        let picked = Command::SelectProject(ProjectId::from("inv"));
        assert_eq!(recorder.sent(), vec![picked]);
        assert!(cx.debug_bounds("space-search").is_none());
    }

    #[gpui::test]
    fn picking_a_locked_folder_unfolds_to_it_and_opens_nothing(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.also_search(drawn_by_git());
        sidebar.update(cx, |this, cx| {
            this.toggle_fold(&RowId::from("demo"), cx);
            this.toggle_fold(&RowId::from("main"), cx);
        });
        still(cx);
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
