use gpui::{Context, Div, ParentElement, Styled, div, px};
use sidebar::{AfterMerge, Command, MergeFacts, MergeStrategy};
use ui::{Button, ButtonSize, ButtonVariant, Checkbox, Select, Surface};

use crate::panels::changes::merge_draft::after_merge;
use crate::panels::changes::merge_lines::LINE_HEIGHT;
use crate::sidebar::Sidebar;
use crate::sidebar::{SPACE_MD, TEXT_SMALL};

const DELETE_LABEL: &str = "Delete this branch and its chats after merging";

impl Sidebar {
    pub(super) fn merge_now(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let after = self.merge.after;
        self.send(Command::Merge { after }, cx);
    }

    pub(super) fn choose_strategy(
        &mut self,
        index: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(strategy) = MergeStrategy::ALL.get(index) else {
            return;
        };
        self.send(Command::SetMergeStrategy(*strategy), cx);
    }

    pub(super) fn set_after(
        &mut self,
        after: AfterMerge,
        cx: &mut Context<'_, Self>,
    ) {
        self.merge.after = after;
        cx.notify();
    }

    pub(super) fn strategy_select(
        current: MergeStrategy,
        cx: &mut Context<'_, Self>,
    ) -> Select {
        let labels = MergeStrategy::ALL
            .iter()
            .map(|s| s.label().into())
            .collect();
        let at = MergeStrategy::ALL.iter().position(|s| *s == current);
        let sidebar = cx.entity();
        Select::new("merge-strategy", labels, at)
            .on(Surface::Chrome)
            .compact()
            .fill()
            .on_change(move |index, _, cx| {
                sidebar.update(cx, |this, cx| this.choose_strategy(index, cx));
            })
    }

    pub(super) fn merge_button(
        facts: MergeFacts<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Button {
        let button = Button::new("merge-confirm", facts.confirm_label())
            .size(ButtonSize::Sm)
            .on_click(cx.listener(|this, _, _, cx| this.merge_now(cx)));
        if !facts.can_merge() {
            return button.disabled();
        }
        button
    }

    pub(super) fn delete_option(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let checked = self.merge.after == AfterMerge::DeleteBranch;
        let sidebar = cx.entity();
        let checkbox = Checkbox::new("merge-delete", checked)
            .on(Surface::Chrome)
            .on_change(move |value, _, cx| {
                sidebar.update(cx, |this, cx| this.set_after(after_merge(value), cx));
            });
        div()
            .flex()
            .items_start()
            .gap(SPACE_MD)
            .text_size(TEXT_SMALL)
            .line_height(px(LINE_HEIGHT))
            .child(checkbox)
            .child(div().flex_1().min_w_0().child(DELETE_LABEL))
    }

    pub(super) fn stop_button(cx: &mut Context<'_, Self>) -> Button {
        Button::new("merge-stop", "Stop and merge")
            .size(ButtonSize::Sm)
            .variant(ButtonVariant::Outline)
            .on_click(cx.listener(|this, _, _, cx| this.send(Command::StopAndMerge, cx)))
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{AfterMerge, Command, MergeBox, MergeStrategy};

    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_controls_send_the_strategy_and_the_merge_they_describe(cx: &mut TestAppContext) {
        let merge = MergeBox {
            parent: Some("main".into()),
            ..MergeBox::default()
        };
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(merge));
        sidebar.update(cx, |this, cx| {
            this.choose_strategy(1, cx);
            this.choose_strategy(MergeStrategy::ALL.len(), cx);
            this.set_after(AfterMerge::DeleteBranch, cx);
            this.merge_now(cx);
        });
        let want = vec![
            Command::SetMergeStrategy(MergeStrategy::ALL[1]),
            Command::Merge {
                after: AfterMerge::DeleteBranch,
            },
        ];
        assert_eq!(recorder.sent(), want);
    }
}
