use std::sync::Arc;

use gpui::{InteractiveElement as _, IntoElement, ParentElement, SharedString, Styled, div, px};
use settings::{Choice, Control, Row};
use ui::{Icon, IconName, OptionList, Select, Tooltip};

use crate::frame::Frame;
use crate::frame::element_id;
use crate::frame::spacing;
use crate::intent::Intent;

const INFO_ICON: f32 = 16.0;

pub(crate) fn select_control(
    frame: &Frame<'_>,
    row: &Row,
) -> impl IntoElement {
    let Control::Select {
        width,
        placeholder,
        hint,
        ..
    } = &row.control()
    else {
        return div();
    };
    let labels = ChoiceLabels(frame.state.choices(row));
    let sink = frame.sink.clone();
    let target = row.clone();
    let select = Select::listed(
        element_id("select", row.key().as_str()),
        labels,
        frame.state.selected_index(row),
    )
    .placeholder(placeholder.clone().unwrap_or_default())
    .width(px(width.pixels()))
    .slim()
    .shrink()
    .on_change(move |index, window, cx| {
        sink.deliver(Intent::Choose(target.clone(), index), (window, cx));
    });
    let key = row.key().as_str().to_owned();
    div()
        .debug_selector(move || format!("row-select-{key}"))
        .flex()
        .items_center()
        .gap(spacing::COMFORTABLE)
        .child(div().flex_1().min_w_0().child(select))
        .children(hint.as_ref().map(|text| info_icon(row, text)))
}

struct ChoiceLabels(Arc<[Choice]>);

impl OptionList for ChoiceLabels {
    fn count(&self) -> usize {
        self.0.len()
    }

    fn label(
        &self,
        index: usize,
    ) -> Option<SharedString> {
        self.0
            .get(index)
            .map(|choice| SharedString::from(choice.label().to_owned()))
    }
}

fn info_icon(
    row: &Row,
    text: &str,
) -> impl IntoElement {
    let id = element_id("hint", row.key().as_str());
    Tooltip::new(
        id,
        text.to_owned(),
        Icon::new(IconName::Info).size(px(INFO_ICON)),
    )
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};
    use settings::{Choice, FakeBackend, Key, Read as _, Snapshot, Value, Values};
    use ui::NativeEntry;
    use ui::testing::answer_menus;

    use crate::intent::Intent;
    use crate::test_support::{inspect, open, open_with, row, run};

    const FAMILIES: usize = 800;

    fn installed_fonts() -> FakeBackend {
        let families = std::iter::once("CalSansUI".to_owned())
            .chain((1..FAMILIES).map(|at| format!("Family {at}")))
            .map(|name| Choice::new(name.clone(), name))
            .collect();
        FakeBackend::new(Snapshot::new(Values::default()).with_choices("fonts", families))
    }

    #[gpui::test]
    fn choosing_an_option_writes_its_value(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let target = row("tabListScope");
        assert_eq!(
            inspect(&harness, cx, |view| view.state.selected_index(&target)),
            Some(0)
        );
        run(&harness, Intent::Choose(target.clone(), 1), cx);
        assert_eq!(
            harness.backend.get(&Key::new("tabListScope")),
            Some(Value::Text("all".to_owned()))
        );
        assert_eq!(
            inspect(&harness, cx, |view| view.state.selected_index(&target)),
            Some(1)
        );
    }

    #[gpui::test]
    fn a_font_select_lists_every_family_when_opened_and_writes_the_picked_one(
        cx: &mut TestAppContext
    ) {
        let asked = answer_menus(cx, |_| Some(vec![500]));
        let (harness, cx) = open_with(cx, "appearance", installed_fonts());
        let target = row("uiFontFamily");
        let select = cx.debug_bounds("row-select-uiFontFamily").unwrap();
        assert!(asked.borrow().is_empty(), "nothing is listed while closed");
        cx.simulate_click(
            point(select.left() + px(20.0), select.center().y),
            Modifiers::none(),
        );
        cx.run_until_parked();
        let entries = asked.borrow()[0].entries.clone();
        assert_eq!(entries.len(), FAMILIES);
        assert!(matches!(
            entries[0],
            NativeEntry::Item { checked: true, .. }
        ));
        assert_eq!(
            harness.backend.get(&Key::new("uiFontFamily")),
            Some(Value::Text("Family 500".to_owned()))
        );
        assert_eq!(
            inspect(&harness, cx, |view| view.state.selected_index(&target)),
            Some(500)
        );
    }
}
