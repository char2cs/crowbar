use std::rc::Rc;

use gpui::prelude::FluentBuilder as _;
use gpui::{Context, ElementId, SharedString};
use sidebar::IconSource;
use ui::{Button, ButtonSize, ButtonVariant, IconName};

use super::{Choose, IconEditor};

impl IconEditor {
    pub(crate) fn offer(
        &mut self,
        sources: Vec<IconSource>,
        choose: Choose,
    ) {
        self.sources = sources;
        self.choose_source = Some(choose);
    }

    pub(super) fn source_buttons(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Button> {
        let Some(choose) = self.choose_source.as_ref() else {
            return Vec::new();
        };
        let busy = self.busy(cx);
        self.sources
            .iter()
            .map(|source| source_button(source, (Rc::clone(choose), busy), cx))
            .collect()
    }
}

fn source_button(
    source: &IconSource,
    (choose, busy): (Choose, bool),
    cx: &mut Context<'_, IconEditor>,
) -> Button {
    let id = source.id.clone();
    let element = ElementId::from(SharedString::from(format!("icon-source-{id}")));
    let on_click = cx.listener(move |this, _, _, cx| this.pressed_source(&choose, &id, cx));
    let button = Button::new(element, source.label.clone())
        .size(ButtonSize::Xs)
        .variant(ButtonVariant::Muted)
        .grow()
        .when(busy, Button::disabled)
        .on_click(on_click);
    match icon_named(&source.icon) {
        Some(icon) => button.icon(icon),
        None => button,
    }
}

impl IconEditor {
    fn pressed_source(
        &mut self,
        choose: &Choose,
        id: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.typing = false;
        choose(id, cx);
        cx.notify();
    }
}

fn icon_named(name: &str) -> Option<IconName> {
    let path = format!("icons/regular/{name}.svg");
    IconName::ALL
        .iter()
        .copied()
        .find(|icon| icon.path() == path)
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;

    use gpui::TestAppContext;

    use super::*;

    fn forge() -> IconSource {
        IconSource {
            id: "forge".into(),
            label: "GitHub".into(),
            icon: "star".into(),
        }
    }

    #[gpui::test]
    fn a_source_button_ends_the_row_and_its_press_names_the_source_and_closes_the_field(
        cx: &mut TestAppContext
    ) {
        let chosen = Rc::new(RefCell::new(Vec::new()));
        let sink = Rc::clone(&chosen);
        let choose: Choose = Rc::new(move |id, _| sink.borrow_mut().push(id.to_owned()));
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (editor, cx) = cx.add_window_view(|_, cx| {
            let mut editor = IconEditor::new((Rc::new(|_, _| {}), Rc::new(|_| false)), cx);
            editor.offer(vec![forge()], choose);
            editor
        });
        cx.run_until_parked();
        let row = cx.debug_bounds("icon-actions").unwrap_or_default();
        editor.update(cx, |this, _| this.typing = true);
        let end = gpui::point(row.right() - gpui::px(4.0), row.center().y);
        cx.simulate_click(end, gpui::Modifiers::none());
        assert_eq!(*chosen.borrow(), ["forge"]);
        assert!(!editor.read_with(cx, |this, _| this.typing));
    }

    #[gpui::test]
    fn no_button_is_drawn_for_a_source_nobody_offered(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (editor, cx) = cx
            .add_window_view(|_, cx| IconEditor::new((Rc::new(|_, _| {}), Rc::new(|_| false)), cx));
        let drawn = editor.update(cx, |this, cx| this.source_buttons(cx).len());
        assert_eq!(drawn, 0);
    }

    #[test]
    fn a_declared_icon_is_a_built_in_by_its_name_and_an_unknown_one_is_left_off() {
        assert_eq!(icon_named("star"), Some(IconName::Star));
        assert_eq!(icon_named("no-such-icon"), None);
    }
}
