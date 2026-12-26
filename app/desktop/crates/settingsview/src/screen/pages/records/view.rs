use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, App, InteractiveElement, IntoElement, ParentElement, Styled, Window, div, px,
};
use settings::{FlagLook, RecordFlag, Tone};
use ui::{
    Badge, BadgeVariant, Button, ButtonSize, ButtonVariant, Icon, IconName, ScaledText, Surface,
    Switch, Theme,
};

use crate::screen::pages::records::drag::sortable;
use crate::screen::pages::records::look::{FLAG_COLUMN, ICON, artwork_image, dot_box, grip};
use settings::{Line, Record};

use crate::frame::Frame;
use crate::frame::element_id;
use crate::frame::icon_named;
use crate::frame::spacing;
use crate::interaction::Intent;
use crate::screen::pages::records::drag::ListedRecord;
use crate::screen::pages::records::look::tone_color;
use crate::screen::pages::records::look::{controls_box, identity_box, row_shell};
use crate::screen::pages::records::settings_link::settings_link;

pub(crate) fn record_view(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement {
    let ListedRecord { source, record, .. } = entry;
    let theme = Theme::of(window, cx);
    let palette = &theme.palette(Surface::Window);
    let leading = leading_icon(record, palette);
    let artwork = record
        .artwork_svg()
        .map(|markup| artwork_image(markup, palette));
    let text = text_column(source, record, &theme);
    let flags = flag_boxes(frame, entry, palette);
    let grip = record.is_movable().then(|| grip(palette));
    let identity = identity_box()
        .children(grip)
        .children(leading)
        .children(artwork)
        .child(text);
    let actions: Vec<AnyElement> = record
        .offered_actions()
        .iter()
        .map(|action| action_button(frame, (source, record), action).into_any_element())
        .collect();
    let link = settings_link(frame, (source, record)).map(IntoElement::into_any_element);
    let controls: Vec<AnyElement> = actions.into_iter().chain(link).chain(flags).collect();
    let row = row_shell(source, record)
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(&theme))
        .child(identity)
        .children((!controls.is_empty()).then(|| controls_box(controls)));
    if record.is_movable() {
        return sortable(row, frame, entry).into_any_element();
    }
    row.into_any_element()
}

fn flag_boxes(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
    palette: &ui::Palette,
) -> Vec<AnyElement> {
    entry
        .record
        .flags()
        .iter()
        .map(|flag| flag_box(frame, entry, (flag, palette)))
        .collect()
}

fn leading_icon(
    record: &Record,
    palette: &ui::Palette,
) -> Option<Icon> {
    let icon = record.icon_stem().and_then(icon_named)?;
    let color = record
        .status_tone()
        .map_or(palette.muted_foreground(), |tone| tone_color(tone, palette));
    Some(Icon::new(icon).size(px(ICON)).color(color))
}

fn text_column(
    source: &str,
    record: &Record,
    theme: &Theme,
) -> impl IntoElement {
    let palette = &theme.palette(Surface::Window);
    let lines: Vec<AnyElement> = record
        .lines()
        .iter()
        .enumerate()
        .map(|(index, line)| {
            let selector = format!("record-line-{source}-{}-{index}", record.id());
            line_text(line, theme)
                .debug_selector(move || selector)
                .into_any_element()
        })
        .collect();
    let waiting = record.update_waiting_line().map(|line| {
        let selector = format!("record-update-{source}-{}", record.id());
        line_text(&line.clone().toned(Tone::Pending), theme)
            .debug_selector(move || selector)
            .into_any_element()
    });
    let selector = format!("record-title-{source}-{}", record.id());
    div()
        .flex()
        .flex_col()
        .gap(spacing::HAIRLINE)
        .flex_1()
        .min_w_0()
        .child(title_line(record, (selector, theme), palette))
        .children(lines)
        .children(waiting)
}

fn title_line(
    record: &Record,
    (selector, theme): (String, &Theme),
    palette: &ui::Palette,
) -> impl IntoElement {
    let aside = record.aside_line().map(|line| {
        div()
            .min_w_0()
            .truncate()
            .text_size(ScaledText::Xs.size(theme))
            .text_color(palette.muted_foreground())
            .child(line.text().to_owned())
    });
    let badge = record
        .badge_line()
        .map(|line| Badge::new(line.text().to_owned()).variant(badge_variant(line.tone())));
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(spacing::COMFORTABLE)
        .min_w_0()
        .child(
            div()
                .debug_selector(move || selector)
                .min_w_0()
                .truncate()
                .text_color(palette.foreground())
                .child(record.title().to_owned()),
        )
        .children(aside)
        .children(badge)
}

fn badge_variant(tone: Tone) -> BadgeVariant {
    match tone {
        Tone::Success => BadgeVariant::Success,
        Tone::Warning => BadgeVariant::Warning,
        Tone::Error => BadgeVariant::Error,
        Tone::Neutral | Tone::Pending => BadgeVariant::Secondary,
    }
}

fn line_family(
    line: &Line,
    theme: &Theme,
) -> &'static str {
    if line.is_mono() {
        return theme.mono_family();
    }
    theme.ui_family()
}

fn line_text(
    line: &Line,
    theme: &Theme,
) -> gpui::Div {
    let palette = &theme.palette(Surface::Window);
    div()
        .font_family(line_family(line, theme))
        .text_size(ScaledText::Xs.size(theme))
        .text_color(tone_color(line.tone(), palette))
        .when(!line.is_wrapping(), Styled::truncate)
        .child(line.text().to_owned())
}

fn flag_box(
    frame: &Frame<'_>,
    entry: ListedRecord<'_>,
    (flag, palette): (&RecordFlag, &ui::Palette),
) -> AnyElement {
    let ListedRecord { source, record, .. } = entry;
    let id = element_id("flag", &format!("{}-{}", record.id(), flag.id()));
    let selector = format!("flag-{}-{}", record.id(), flag.id());
    if flag.look() == FlagLook::Dot {
        return dot_box(flag, palette)
            .debug_selector(move || selector)
            .into_any_element();
    }
    let toggled = flag_intent(source, record, flag.id());
    let sink = frame.sink.clone();
    let switch = Switch::new(id, flag.is_on())
        .on_change(move |on, window, cx| sink.deliver(toggled(bool::from(on)), (window, cx)));
    div()
        .debug_selector(move || selector)
        .flex()
        .justify_center()
        .w(px(FLAG_COLUMN))
        .child(switch)
        .into_any_element()
}

fn flag_intent(
    source: &str,
    record: &Record,
    flag: &str,
) -> impl Fn(bool) -> Intent + 'static {
    let (source, record, flag) = (source.to_owned(), record.id().to_owned(), flag.to_owned());
    move |on| Intent::Flag {
        source: source.clone(),
        record: record.clone(),
        flag: flag.clone(),
        on,
    }
}

fn action_button(
    frame: &Frame<'_>,
    (source, record): (&str, &Record),
    action: &settings::RecordAction,
) -> impl IntoElement {
    let id = element_id("record-action", &format!("{}-{}", record.id(), action.id()));
    let intent = Intent::RunRecord {
        source: source.to_owned(),
        record: record.id().to_owned(),
        action: action.clone(),
    };
    let icon = icon_named(action.icon()).unwrap_or(IconName::Trash);
    let button = match action.label() {
        Some(label) => Button::new(id, label.to_owned())
            .boxed()
            .icon(icon)
            .shrink(),
        None => Button::icon_only(id, icon),
    };
    button
        .when(action.is_disabled(), Button::disabled)
        .variant(ButtonVariant::Outline)
        .size(ButtonSize::Sm)
        .on_click(frame.sink.send(intent))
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
            .flag(RecordFlag::new("connected", "Installed").as_dot())
            .flag(RecordFlag::new("mcp", "Tools"))
            .flag(RecordFlag::new("enabled", "Enabled"))
            .movable();
        let cx = narrowed(cx, "providers", (AGENT_RECORDS, agent));
        let row = cx.debug_bounds("record-agents-claude").unwrap();
        let columns = cx.debug_bounds("list-columns-agents").unwrap();
        for selector in [
            "flag-claude-connected",
            "flag-claude-mcp",
            "flag-claude-enabled",
        ] {
            let flag = cx.debug_bounds(selector).unwrap();
            assert!(flag.left() >= row.left(), "{selector} {flag:?} {row:?}");
            assert!(flag.right() <= row.right(), "{selector} {flag:?} {row:?}");
        }
        for selector in ["column-Installed", "column-Tools", "column-Enabled"] {
            let column = cx.debug_bounds(selector).unwrap();
            assert!(column.left() >= columns.left(), "{selector} {column:?}");
            assert!(column.right() <= columns.right(), "{selector} {column:?}");
        }
    }

    #[gpui::test]
    fn a_switch_stands_under_its_heading_beside_the_row_s_buttons(cx: &mut TestAppContext) {
        let agent = Record::new("claude", "Claude Code")
            .flag(RecordFlag::new("enabled", "Enabled"))
            .action(RecordAction::new("uninstall", "trash", "Uninstall"));
        let backend = backend().with_records(AGENT_RECORDS, Records::Ready(vec![agent]));
        let (_harness, cx) = open_with(cx, "providers", backend);
        let column = cx.debug_bounds("column-Enabled").unwrap();
        let flag = cx.debug_bounds("flag-claude-enabled").unwrap();
        assert_eq!(flag.center().x, column.center().x, "{flag:?} {column:?}");
    }

    #[gpui::test]
    fn a_record_shows_its_update_waiting_row_and_a_disabled_action_does_nothing(
        cx: &mut TestAppContext
    ) {
        let waiting = Record::new("dw", "Workflows")
            .update_waiting(Line::plain("Update 0.9.1 waiting for review"))
            .action(RecordAction::new("uninstall", "trash", "Uninstall").disabled());
        let backend = backend().with_records(HOST_RECORDS, Records::Ready(vec![waiting]));
        let (harness, cx) = open_with(cx, "hosts", backend);
        assert!(cx.debug_bounds("record-update-hosts-dw").is_some());
        let button = cx
            .debug_bounds("record-action-dw-uninstall")
            .or_else(|| cx.debug_bounds("record-hosts-dw"))
            .unwrap();
        cx.simulate_click(button.center(), gpui::Modifiers::none());
        assert_eq!(harness.backend.commands().len(), 0);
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
