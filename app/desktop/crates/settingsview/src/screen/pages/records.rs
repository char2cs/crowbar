mod controls;
mod drag;
pub(crate) mod extension_state;
mod look;
mod opening_row;
pub(crate) mod test_support;
mod view;

pub(crate) use controls::{action_buttons, flag_switch};
pub(crate) use look::{RowShape, note_text, record_text, row_shell, tone_ink, written};

use gpui::{
    AnyElement, App, Div, InteractiveElement as _, IntoElement, ParentElement as _, Styled as _,
    Window, div, px,
};
use settings::{ListBlock, Record, Records};
use ui::{Button, ButtonSize, ButtonVariant};

use crate::frame::Frame;
use crate::frame::spacing;
use crate::interaction::Intent;
use crate::interaction::arranged;
use crate::screen::pages::block::section_title;
use crate::screen::pages::records::drag::ListedRecord;
use crate::screen::pages::records::view::{FLAG_COLUMN, record_view};

const COLUMN_HEADER: gpui::Pixels = px(22.0);

pub(crate) fn list_view(
    frame: &Frame<'_>,
    list: &ListBlock,
    (window, cx): (&mut Window, &mut App),
) -> Option<Div> {
    let body = list_body(frame, list, (&mut *window, &mut *cx))?;
    let title = list
        .title()
        .map(|title| section_title(title, None, window, cx));
    Some(div().flex().flex_col().children(title).child(body))
}

fn list_body(
    frame: &Frame<'_>,
    list: &ListBlock,
    (window, cx): (&mut Window, &mut App),
) -> Option<AnyElement> {
    match frame.records.records(list.source()) {
        Records::Loading => said(list.loading(), window, cx),
        Records::Failed => failed(frame, list, window, cx),
        Records::Ready(records) if records.is_empty() => said(list.empty(), window, cx),
        Records::Ready(records) => {
            Some(table(frame, (list, &records), (window, cx)).into_any_element())
        },
    }
}

fn said(
    text: Option<&str>,
    window: &Window,
    cx: &App,
) -> Option<AnyElement> {
    text.map(|text| note_text(text, window, cx).into_any_element())
}

fn failed(
    frame: &Frame<'_>,
    list: &ListBlock,
    window: &Window,
    cx: &App,
) -> Option<AnyElement> {
    let text = list.failed()?;
    let retry = Intent::Retry(list.source().to_owned());
    let row = div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(spacing::COMFORTABLE)
        .child(note_text(text, window, cx))
        .child(
            Button::new("list-retry", "Retry")
                .variant(ButtonVariant::Outline)
                .size(ButtonSize::Xs)
                .on_click(frame.sink.send(retry)),
        );
    Some(row.into_any_element())
}

fn table(
    frame: &Frame<'_>,
    listed: (&ListBlock, &[Record]),
    (window, cx): (&mut Window, &mut App),
) -> Div {
    let (list, records) = listed;
    let source = list.source();
    let shape = shape_of(list);
    let rows: Vec<AnyElement> = arranged(frame.lift, source, records)
        .into_iter()
        .enumerate()
        .map(|placed| {
            let entry = ListedRecord::new(source, placed, shape);
            record_view(frame, entry, (&mut *window, &mut *cx))
        })
        .collect();
    let header = list
        .is_columned()
        .then(|| flag_header((source, records), window, cx));
    div().flex().flex_col().children(header).children(rows)
}

fn shape_of(list: &ListBlock) -> RowShape {
    if list.is_columned() {
        return RowShape::Columned;
    }
    RowShape::Tall
}

fn flag_header(
    (source, records): (&str, &[Record]),
    window: &Window,
    cx: &App,
) -> Div {
    let flags = records.first().map_or_default(Record::flags);
    let cells = flags.iter().map(|flag| {
        let selector = format!("column-{}", flag.label());
        div()
            .debug_selector(move || selector)
            .w(FLAG_COLUMN)
            .flex()
            .justify_center()
            .child(note_text(flag.label(), window, cx))
    });
    let selector = format!("list-columns-{source}");
    div()
        .debug_selector(move || selector)
        .flex()
        .flex_wrap()
        .justify_end()
        .min_h(COLUMN_HEADER)
        .children(cells)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{
        AGENT_RECORDS, EXTENSION_RECORDS, ExtensionSection, Record, RecordCommand, RecordFlag,
        SESSION_RECORDS,
    };

    use crate::interaction::Intent;
    use crate::screen::pages::records::test_support::{open_extensions, open_with_lists};
    use crate::test_support::{open, run};

    #[gpui::test]
    fn retry_asks_the_backend_to_refresh_the_failed_list(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "active-sessions");
        run(&harness, Intent::Retry(SESSION_RECORDS.to_owned()), cx);
        assert_eq!(
            harness.backend.commands(),
            [(
                SESSION_RECORDS.to_owned(),
                String::new(),
                RecordCommand::Refresh
            )]
        );
    }

    #[gpui::test]
    fn the_agents_stand_under_their_columns_and_the_note_above_them(cx: &mut TestAppContext) {
        let (_harness, cx) = open(cx, "providers");
        let note = cx.debug_bounds("page-heading").unwrap();
        let header = cx.debug_bounds("list-columns-agents").unwrap();
        let first = cx.debug_bounds("record-agents-claude").unwrap();
        assert_eq!(header.top() - note.bottom(), gpui::px(10.0));
        assert_eq!(header.size.height, gpui::px(22.0));
        assert_eq!(first.top(), header.bottom());
    }

    #[gpui::test]
    fn only_a_columned_list_heads_its_switches(cx: &mut TestAppContext) {
        let on = Record::new("git", "Git").flag(RecordFlag::new("enabled", "Enabled").on());
        let (_view, cx) = open_extensions(cx, "extensions", vec![on]);
        assert!(cx.debug_bounds("record-extensions-git").is_some());
        assert!(cx.debug_bounds("list-columns-extensions").is_none());
        assert!(cx.debug_bounds("column-Enabled").is_none());
    }

    #[gpui::test]
    fn a_quiet_list_with_nothing_to_say_leaves_no_title_behind(cx: &mut TestAppContext) {
        let git = Record::new("git", "Git").flag(RecordFlag::new("enabled", "Enabled").on());
        let quiet = ExtensionSection::Uninstall.source("git");
        let lists = |held: Vec<Record>| {
            vec![
                (EXTENSION_RECORDS, vec![git.clone()]),
                (quiet.as_str(), held),
            ]
        };
        let (_view, bare) = open_with_lists(cx, "extension-git", lists(Vec::new()));
        assert!(bare.debug_bounds("section-title-Uninstall").is_none());
        let removable = vec![Record::new("git", "Git")];
        let (_view, held) = open_with_lists(cx, "extension-git", lists(removable));
        assert!(held.debug_bounds("section-title-Uninstall").is_some());
    }

    #[gpui::test]
    fn a_ready_list_and_its_sibling_states_render_on_one_page(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "providers");
        run(&harness, Intent::Retry(AGENT_RECORDS.to_owned()), cx);
        assert_eq!(harness.backend.commands().len(), 1);
    }
}
