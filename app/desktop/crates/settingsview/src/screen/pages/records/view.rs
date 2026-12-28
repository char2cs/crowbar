use gpui::{
    AnyElement, App, Div, InteractiveElement as _, IntoElement, ParentElement as _, Pixels,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use settings::RecordFlag;
use ui::{Icon, IconName, Palette, Surface, Theme};

use crate::frame::Frame;
use crate::frame::element_id;
use crate::interaction::Intent;
use crate::screen::pages::records::controls::{action_buttons, flag_switch};
use crate::screen::pages::records::drag::ListedRecord;
use crate::screen::pages::records::drag::sortable;
use crate::screen::pages::records::look::{GRIP, artwork_image, grip, leading_icon};
use crate::screen::pages::records::look::{controls_box, identity_box, record_text, row_shell};
use crate::screen::pages::records::opening_row::opening_row;

pub(crate) const FLAG_COLUMN: Pixels = px(64.0);
const CHEVRON: Pixels = px(12.0);

pub(crate) fn record_view(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
    (window, cx): (&mut Window, &mut App),
) -> AnyElement {
    let ListedRecord { source, record, .. } = entry;
    let theme = Theme::of(window, cx);
    let row = row_shell((source, record.id()), entry.shape(), &theme);
    let text = identity(entry, &theme);
    let held = controls(frame, entry, &theme);
    let id = element_id("record", &format!("{source}-{}", record.id()));
    if let Some(page) = record.opens() {
        let opens = (frame.sink, Intent::Select(page.clone()));
        let row = opening_row((id, row), opens, (window, cx));
        return row.child(text).children(held).into_any_element();
    }
    let row = row.child(text).children(held);
    if record.is_movable() {
        return sortable(row.id(id), frame, entry).into_any_element();
    }
    row.into_any_element()
}

fn identity(
    entry: ListedRecord<'_>,
    theme: &Theme,
) -> Div {
    let ListedRecord { source, record, .. } = entry;
    let palette = &theme.palette(Surface::Window);
    let artwork = record.artwork_svg();
    identity_box()
        .children(handle(entry, palette))
        .children(leading_icon(record, palette))
        .children(artwork.map(|markup| artwork_image(markup, palette)))
        .child(record_text(source, record, theme))
}

fn handle(
    entry: ListedRecord<'_>,
    palette: &Palette,
) -> Option<Div> {
    let place = div().flex_none().size(GRIP);
    if entry.record.is_movable() {
        return Some(place.child(grip(palette)));
    }
    (!entry.columns.is_empty()).then_some(place)
}

fn controls(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
    theme: &Theme,
) -> Option<Div> {
    let ListedRecord { source, record, .. } = entry;
    let mut held = action_buttons(frame.sink, (source, record));
    held.extend(switches(frame, entry));
    let Some(_) = record.opens() else {
        return (!held.is_empty()).then(|| controls_box(held));
    };
    let id = element_id("record-controls", &format!("{source}-{}", record.id()));
    let own = (!held.is_empty()).then(|| {
        controls_box(held)
            .id(id)
            .on_click(|_, _, cx| cx.stop_propagation())
            .into_any_element()
    });
    let marks = own.into_iter().chain([chevron(source, record, theme)]);
    Some(controls_box(marks.collect()))
}

fn switches(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
) -> Option<AnyElement> {
    let ListedRecord { source, record, .. } = entry;
    let switch = |flag: &RecordFlag| flag_switch(frame.sink, (source, record), flag);
    let flags = record.flags();
    let cells: Vec<Div> = match entry.columns {
        [] => flags.iter().map(|flag| div().child(switch(flag))).collect(),
        columns => columns
            .iter()
            .filter(|_| !flags.is_empty())
            .map(|column| {
                let held = flags.iter().find(|flag| flag.id() == column.flag());
                cell((record.id(), column.flag())).children(held.map(switch))
            })
            .collect(),
    };
    (!cells.is_empty()).then(|| {
        div()
            .flex()
            .flex_wrap()
            .justify_end()
            .children(cells)
            .into_any_element()
    })
}

fn cell((record, column): (&str, &str)) -> Div {
    let selector = format!("cell-{record}-{column}");
    div()
        .debug_selector(move || selector)
        .flex()
        .justify_center()
        .w(FLAG_COLUMN)
}

fn chevron(
    source: &str,
    record: &settings::Record,
    theme: &Theme,
) -> AnyElement {
    let selector = format!("record-chevron-{source}-{}", record.id());
    let color = theme.palette(Surface::Window).muted_foreground();
    div()
        .debug_selector(move || selector)
        .flex_none()
        .child(Icon::new(IconName::CaretRight).size(CHEVRON).color(color))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext, px, size};
    use settings::{
        AGENT_RECORDS, HOST_RECORDS, Line, Record, RecordAction, RecordCommand, RecordFlag, Records,
    };

    use crate::interaction::Intent;
    use crate::test_support::{backend, open, open_with, run};

    const NARROWEST_PANE: f32 = 160.0;
    const ONE_LINE: f32 = 24.0;

    fn narrowed<'a>(
        cx: &'a mut TestAppContext,
        page: &str,
        (source, record): (&str, Record),
    ) -> &'a mut VisualTestContext {
        let backend = backend().with_records(source, Records::Ready(vec![record]));
        let (_, cx) = open_with(cx, page, backend);
        cx.simulate_resize(size(px(NARROWEST_PANE), px(900.0)));
        cx.run_until_parked();
        cx
    }

    #[gpui::test]
    fn a_name_in_the_narrowest_pane_stays_on_one_line_inside_its_row(cx: &mut TestAppContext) {
        let host = Record::new("local", "An-extraordinarily-long-host-name")
            .icon("desktop")
            .line(Line::plain("This computer"));
        let cx = narrowed(cx, "hosts", (HOST_RECORDS, host));
        let row = cx.debug_bounds("record-hosts-local").unwrap();
        for selector in ["record-title-hosts-local", "record-line-hosts-local-0"] {
            let text = cx.debug_bounds(selector).unwrap();
            assert!(text.size.height < px(ONE_LINE), "{selector} {text:?}");
            assert!(text.right() <= row.right(), "{selector} {text:?} {row:?}");
            assert!(text.size.width > px(0.0), "{selector} {text:?}");
        }
    }

    #[gpui::test]
    fn an_agent_s_switches_stay_inside_its_row_in_the_narrowest_pane(cx: &mut TestAppContext) {
        let agent = Record::new("claude", "Claude Code")
            .action(RecordAction::text("remove", "Remove"))
            .flag(RecordFlag::new("mcp", "Tools"))
            .flag(RecordFlag::new("enabled", "Enabled"))
            .movable();
        let cx = narrowed(cx, "providers", (AGENT_RECORDS, agent));
        let row = cx.debug_bounds("record-agents-claude").unwrap();
        let columns = cx.debug_bounds("list-columns-agents").unwrap();
        for selector in [
            "record-action-claude-remove",
            "flag-claude-mcp",
            "flag-claude-enabled",
        ] {
            let flag = cx.debug_bounds(selector).unwrap();
            assert!(flag.left() >= row.left(), "{selector} {flag:?} {row:?}");
            assert!(flag.right() <= row.right(), "{selector} {flag:?} {row:?}");
        }
        for selector in ["column-Tools", "column-Enabled"] {
            let column = cx.debug_bounds(selector).unwrap();
            assert!(column.left() >= columns.left(), "{selector} {column:?}");
            assert!(column.right() <= columns.right(), "{selector} {column:?}");
        }
    }

    #[gpui::test]
    fn each_switch_stands_under_its_heading_with_the_row_s_buttons_before_them(
        cx: &mut TestAppContext
    ) {
        let agent = Record::new("mine", "Mine")
            .flag(RecordFlag::new("mcp", "Tools"))
            .flag(RecordFlag::new("enabled", "Enabled"))
            .action(RecordAction::text("remove", "Remove"));
        let backend = backend().with_records(AGENT_RECORDS, Records::Ready(vec![agent]));
        let (_harness, cx) = open_with(cx, "providers", backend);
        let row = cx.debug_bounds("record-agents-mine").unwrap();
        for (column, flag) in [
            ("column-Tools", "flag-mine-mcp"),
            ("column-Enabled", "flag-mine-enabled"),
        ] {
            let column = cx.debug_bounds(column).unwrap();
            let flag = cx.debug_bounds(flag).unwrap();
            assert_eq!(flag.center().x, column.center().x, "{flag:?} {column:?}");
        }
        let last = cx.debug_bounds("flag-mine-enabled").unwrap();
        assert_eq!(row.right() - last.center().x, px(32.0));
        assert_eq!(row.size.height, px(46.0));
        let remove = cx.debug_bounds("record-action-mine-remove").unwrap();
        let tools = cx.debug_bounds("flag-mine-mcp").unwrap();
        assert!(remove.right() < tools.left(), "{remove:?} {tools:?}");
    }

    #[gpui::test]
    fn an_agent_without_a_tools_switch_leaves_that_cell_empty_under_its_heading(
        cx: &mut TestAppContext
    ) {
        let enabled = || RecordFlag::new("enabled", "Enabled").on();
        let without = Record::new("bare", "Bare").flag(enabled()).movable();
        let with = Record::new("full", "Full")
            .flag(RecordFlag::new("mcp", "Tools"))
            .flag(enabled())
            .movable();
        let backend = backend().with_records(AGENT_RECORDS, Records::Ready(vec![without, with]));
        let (harness, cx) = open_with(cx, "providers", backend);
        let middle = |cx: &mut VisualTestContext, selector| {
            let bounds = cx.debug_bounds(selector);
            bounds.map(|bounds| bounds.center().x)
        };
        let tools = middle(cx, "column-Tools");
        assert!(
            tools.is_some(),
            "the first agent does not decide the headings"
        );
        assert_eq!(middle(cx, "cell-bare-mcp"), tools);
        assert_eq!(middle(cx, "flag-bare-mcp"), None);
        assert_eq!(middle(cx, "flag-full-mcp"), tools);
        let ends = ["column-Enabled", "flag-bare-enabled", "flag-full-enabled"];
        let [heading, bare, full] = ends.map(|selector| middle(cx, selector));
        assert_eq!((bare, full), (heading, heading));
        let empty = cx.debug_bounds("cell-bare-mcp").unwrap();
        cx.simulate_click(empty.center(), gpui::Modifiers::none());
        assert_eq!(harness.backend.commands(), [], "nothing to switch there");
    }

    #[gpui::test]
    fn a_blocked_agent_keeps_its_row_with_its_error_and_only_its_remove_button(
        cx: &mut TestAppContext
    ) {
        let working = Record::new("claude", "Claude Code")
            .icon("robot")
            .tag("Default")
            .flag(RecordFlag::new("enabled", "Enabled").on())
            .movable();
        let blocked = Record::new("mine", "mine")
            .icon("robot")
            .tag("Custom")
            .line(Line::plain("models, line 12: unknown field").wrapping())
            .action(RecordAction::text("remove", "Remove"));
        let backend = backend().with_records(AGENT_RECORDS, Records::Ready(vec![working, blocked]));
        let (harness, cx) = open_with(cx, "providers", backend);
        assert!(cx.debug_bounds("tag-claude-Default").is_some());
        assert!(cx.debug_bounds("tag-mine-Custom").is_some());
        assert!(cx.debug_bounds("record-line-agents-mine-0").is_some());
        assert!(cx.debug_bounds("flag-mine-enabled").is_none());
        let left = |cx: &mut VisualTestContext, selector| cx.debug_bounds(selector).unwrap().left();
        let names = ["record-title-agents-claude", "record-title-agents-mine"];
        let [working, broken] = names.map(|name| left(cx, name));
        assert_eq!(working, broken, "with no handle its name keeps its place");
        let row = cx.debug_bounds("record-title-agents-mine").unwrap();
        let over = cx.debug_bounds("record-agents-claude").unwrap();
        let none = gpui::Modifiers::none();
        cx.simulate_mouse_down(row.center(), gpui::MouseButton::Left, none);
        cx.simulate_mouse_move(over.center(), gpui::MouseButton::Left, none);
        cx.simulate_mouse_up(over.center(), gpui::MouseButton::Left, none);
        assert_eq!(harness.backend.commands(), [], "it cannot be dragged");
    }

    fn last(harness: &crate::test_support::Harness) -> (String, RecordCommand) {
        let (_, record, command) = harness.backend.commands().pop().unwrap();
        (record, command)
    }

    #[gpui::test]
    fn flags_and_moves_reach_the_backend_as_record_commands(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "providers");
        let flag = Intent::Flag {
            source: AGENT_RECORDS.to_owned(),
            record: "codex".to_owned(),
            flag: "enabled".to_owned(),
            on: true,
        };
        run(&harness, flag, cx);
        assert_eq!(
            last(&harness),
            (
                "codex".to_owned(),
                RecordCommand::SetFlag {
                    flag: "enabled".to_owned(),
                    on: true
                }
            )
        );
        let up = Intent::Reorder {
            source: AGENT_RECORDS.to_owned(),
            record: "codex".to_owned(),
            to: 0,
        };
        run(&harness, up, cx);
        assert_eq!(
            last(&harness),
            ("codex".to_owned(), RecordCommand::Move { to: 0 })
        );
    }
}
