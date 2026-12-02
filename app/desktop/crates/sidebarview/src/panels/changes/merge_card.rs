use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, FontWeight, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{AfterMerge, Command, MergeBox, MergeFacts, MergeStrategy, Uncommitted};
use ui::{
    Button, ButtonSize, ButtonVariant, Checkbox, Icon, IconName, Palette, Select, Surface, Theme,
    radius,
};

use crate::panels::changes::merge_draft::after_merge;
use crate::panels::changes::merge_lines::{LINE_HEIGHT, note, path_row, row_pitch};
use crate::panels::{Extents, VirtualRows};
use crate::sidebar::Sidebar;
use crate::sidebar::{ICON_LARGE, SPACE_LG, SPACE_MD, SPACE_SM, SPACE_XS, TEXT_BODY, TEXT_SMALL};

const LIST_MAX_HEIGHT: f32 = 160.0;
const DELETE_LABEL: &str = "Delete this branch and its chats after merging";

impl Sidebar {
    pub(crate) fn merge_card(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let merge = self.data.merge_box()?;
        let facts = MergeFacts::of(&merge);
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let header = div()
            .flex()
            .items_center()
            .gap(SPACE_MD)
            .p(SPACE_LG)
            .text_size(TEXT_BODY)
            .font_weight(FontWeight::MEDIUM)
            .child(
                Icon::new(IconName::GitMerge)
                    .size(ICON_LARGE)
                    .color(palette.muted_foreground()),
            )
            .child(facts.title());
        let mut card = div()
            .flex()
            .flex_col()
            .mx(SPACE_SM)
            .my(SPACE_XS)
            .rounded(radius::XL)
            .border_1()
            .border_color(palette.border())
            .bg(palette.card())
            .text_color(palette.foreground())
            .child(header);
        if facts.shows_content() {
            card = card.child(self.merge_content((&merge, facts), palette, cx));
        }
        Some(card.into_any_element())
    }

    fn merge_content(
        &mut self,
        (merge, facts): (&MergeBox, MergeFacts<'_>),
        palette: &Palette,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let mut content = div()
            .flex()
            .flex_col()
            .gap(SPACE_MD)
            .px(SPACE_LG)
            .pb(SPACE_LG);
        if facts.offers_commit() {
            content = content.child(self.commit_form((merge, facts), cx));
        }
        content = content
            .child(Self::strategy_select(merge.strategy, cx))
            .child(Self::merge_button(facts, cx))
            .child(self.delete_option(cx));
        let notes = [
            merge
                .blocked
                .clone()
                .map(|text| (text, palette.muted_foreground())),
            merge
                .working
                .clone()
                .map(|text| (text, palette.muted_foreground())),
            merge
                .error
                .clone()
                .map(|text| (text, palette.destructive())),
        ];
        for (text, color) in notes.into_iter().flatten() {
            content = content.child(note(text, color));
        }
        if facts.offers_stop() {
            content = content.child(Self::stop_button(cx));
        }
        content
    }

    fn commit_form(
        &mut self,
        (merge, facts): (&MergeBox, MergeFacts<'_>),
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let ticked = self.merge.ticked(&merge.uncommitted);
        let list = div()
            .id("merge-paths")
            .max_h(px(LIST_MAX_HEIGHT))
            .overflow_y_scroll()
            .debug_selector(|| "merge-paths".into())
            .child(Self::path_rows(&merge.uncommitted, cx));
        let commit = Button::new("merge-commit", facts.commit_label(ticked))
            .size(ButtonSize::Sm)
            .variant(ButtonVariant::Secondary)
            .on_click(cx.listener(|this, _, _, cx| this.commit_changes(cx)));
        let drafted = !self.merge.message.read(cx).text().trim().is_empty();
        let ready = drafted && facts.can_commit(ticked);
        let commit = commit.when(!ready, Button::disabled);
        div()
            .flex()
            .flex_col()
            .gap(SPACE_MD)
            .child(list)
            .child(self.merge.message.clone())
            .child(commit)
    }

    fn path_rows(
        uncommitted: &Uncommitted,
        cx: &mut Context<'_, Self>,
    ) -> VirtualRows {
        let gap = f32::from(SPACE_XS);
        let extents = Extents::Uniform {
            pitch: row_pitch(),
            count: uncommitted.len(),
        };
        let (uncommitted, owner) = (uncommitted.clone(), cx.entity());
        VirtualRows::new(extents.trimmed(gap), move |range, _, cx| {
            let skipped = &owner.read(cx).merge.skipped;
            range
                .filter_map(|at| uncommitted.get(at))
                .map(|path| path_row(path, skipped, &owner).into_any_element())
                .collect()
        })
    }

    fn merge_now(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let after = self.merge.after;
        self.send(Command::Merge { after }, cx);
    }

    pub(crate) fn toggle_path(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.merge.toggle(path);
        cx.notify();
    }

    fn choose_strategy(
        &mut self,
        index: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(strategy) = MergeStrategy::ALL.get(index) else {
            return;
        };
        self.send(Command::SetMergeStrategy(*strategy), cx);
    }

    fn set_after(
        &mut self,
        after: AfterMerge,
        cx: &mut Context<'_, Self>,
    ) {
        self.merge.after = after;
        cx.notify();
    }

    pub(crate) fn commit_changes(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(merge) = self.data.merge_box() else {
            return;
        };
        let message = self.merge.message.read(cx).text().trim().to_owned();
        if message.is_empty()
            || !MergeFacts::of(&merge).can_commit(self.merge.ticked(&merge.uncommitted))
        {
            return;
        }
        let paths = self.merge.paths(&merge.uncommitted);
        self.send(Command::CommitChanges { message, paths }, cx);
        self.merge
            .message
            .update(cx, |field, cx| field.set_text("", cx));
        self.merge.skipped.clear();
    }

    fn strategy_select(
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

    fn merge_button(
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

    fn delete_option(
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

    fn stop_button(cx: &mut Context<'_, Self>) -> Button {
        Button::new("merge-stop", "Stop and merge")
            .size(ButtonSize::Sm)
            .variant(ButtonVariant::Outline)
            .on_click(cx.listener(|this, _, _, cx| this.send(Command::StopAndMerge, cx)))
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{AfterMerge, Command, MergeBox, MergeWork};

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    fn open_box() -> MergeBox {
        MergeBox {
            parent: Some("main".into()),
            uncommitted: ["a.rs", "b.rs"].map(str::to_owned).into_iter().collect(),
            ..MergeBox::default()
        }
    }

    #[gpui::test]
    fn the_buttons_send_the_commands_the_box_describes(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(open_box()));
        sidebar.update(cx, |this, cx| {
            this.toggle_path("b.rs", cx);
            this.set_after(AfterMerge::DeleteBranch, cx);
            this.merge
                .message
                .update(cx, |field, cx| field.set_text("fix", cx));
            this.commit_changes(cx);
            this.merge_now(cx);
        });
        let want = vec![
            Command::CommitChanges {
                message: "fix".into(),
                paths: vec!["a.rs".into()],
            },
            Command::Merge {
                after: AfterMerge::DeleteBranch,
            },
        ];
        assert_eq!(recorder.sent(), want);
    }

    #[gpui::test]
    fn submitting_the_message_commits_the_ticked_files(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(open_box()));
        sidebar.update(cx, |this, cx| {
            this.merge
                .message
                .update(cx, |field, cx| field.set_text("fix", cx));
            this.merge
                .message
                .update(cx, |_, cx| cx.emit(ui::TextInputEvent::Submitted));
        });
        let want = vec![Command::CommitChanges {
            message: "fix".into(),
            paths: vec!["a.rs".into(), "b.rs".into()],
        }];
        assert_eq!(recorder.sent(), want);
    }

    #[gpui::test]
    fn a_running_commit_blocks_another(cx: &mut TestAppContext) {
        let busy = MergeBox {
            work: MergeWork::Committing,
            ..open_box()
        };
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(busy));
        sidebar.update(cx, |this, cx| {
            this.merge
                .message
                .update(cx, |field, cx| field.set_text("again", cx));
            this.commit_changes(cx);
        });
        assert_eq!(recorder.sent(), Vec::<Command>::new());
    }

    const MANY: usize = 20_000;
    const PITCH: f32 = 20.0;

    fn path_at(index: usize) -> String {
        format!("src/f{index:05}.rs")
    }

    fn many_uncommitted() -> MergeBox {
        MergeBox {
            parent: Some("main".into()),
            uncommitted: (0..MANY).map(path_at).collect(),
            ..MergeBox::default()
        }
    }

    fn row_at(
        cx: &mut gpui::VisualTestContext,
        index: usize,
    ) -> Option<gpui::Bounds<gpui::Pixels>> {
        let selector = format!("merge-path-{}", path_at(index));
        cx.debug_bounds(Box::leak(selector.into_boxed_str()))
    }

    fn scroll_the_paths(
        cx: &mut gpui::VisualTestContext,
        rows: u16,
    ) {
        let list = cx.debug_bounds("merge-paths").expect("the list");
        cx.simulate_event(gpui::ScrollEvent {
            position: list.center(),
            delta: gpui::ScrollDelta::Pixels(point(px(0.0), px(-f32::from(rows) * PITCH))),
            ..gpui::ScrollEvent::default()
        });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn with_twenty_thousand_uncommitted_files_only_the_rows_in_view_are_built(
        cx: &mut TestAppContext
    ) {
        let data = DemoShell::reference().with_merge_box(many_uncommitted());
        let (_, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        let first = row_at(cx, 0).expect("the first path");
        let second = row_at(cx, 1).expect("the second path");
        assert_eq!(
            second.top() - first.top(),
            px(PITCH),
            "a path is 20px apart"
        );
        assert!(row_at(cx, 30).is_none(), "a path far below the view");
        assert!(row_at(cx, MANY - 1).is_none(), "the last path");
        scroll_the_paths(cx, 20_000);
        let last = row_at(cx, MANY - 1).expect("the last path after scrolling to it");
        let list = cx.debug_bounds("merge-paths").expect("the list");
        assert!(
            last.bottom() <= list.bottom(),
            "the last path ends the list"
        );
        assert!(row_at(cx, 0).is_none(), "the first path scrolled away");
    }

    #[gpui::test]
    fn a_short_list_is_as_tall_as_its_paths_with_a_gap_between_them(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(open_box()));
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        let list = cx.debug_bounds("merge-paths").expect("the list");
        assert_eq!(list.size.height, px(2.0 * 16.0 + 4.0));
    }

    #[gpui::test]
    fn a_path_far_down_the_list_unticks_after_scrolling_to_it(cx: &mut TestAppContext) {
        let data = DemoShell::reference().with_merge_box(many_uncommitted());
        let (recorder, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        scroll_the_paths(cx, 12_000);
        let target = path_at(12_000);
        let row = row_at(cx, 12_000).expect("the path scrolled to");
        cx.simulate_click(
            point(row.left() + px(8.0), row.center().y),
            gpui::Modifiers::none(),
        );
        sidebar.update(cx, |this, cx| {
            assert!(this.merge.skipped.contains(&target));
            this.merge
                .message
                .update(cx, |field, cx| field.set_text("fix", cx));
            this.commit_changes(cx);
        });
        let sent = recorder.sent();
        let [Command::CommitChanges { paths, .. }] = sent.as_slice() else {
            panic!("one commit, got {sent:?}");
        };
        assert_eq!(paths.len(), MANY - 1);
        assert!(!paths.contains(&target));
    }

    #[gpui::test]
    fn an_empty_message_commits_nothing(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::reference().with_merge_box(open_box()));
        sidebar.update(cx, Sidebar::commit_changes);
        assert_eq!(recorder.sent(), Vec::<Command>::new());
    }
}
