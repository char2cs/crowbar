use gpui::{
    AnyElement, AnyView, Context, Div, InteractiveElement, IntoElement, MouseButton,
    MouseDownEvent, ParentElement, Styled, Window, div, px,
};
use layout::{PaneGroup, Presentation, Rect, ViewMode};
use protocol::PaneId;
use ui::{Motion, Sash, Surface};

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::LayoutView;
use crate::layout_view::hover_source::HoverSource;
use crate::layout_view::pane::ide_card::IdeCard;
use crate::layout_view::pane::pane_cell::{PaneCell, PressableParts};
use crate::layout_view::pane::pane_ground::within;
use crate::layout_view::swipe::laid_group::LaidGroup;
use crate::layoutview::radius_under;

impl LayoutView {
    #[must_use]
    pub fn ide_shown(
        &self,
        pane: &PaneId,
    ) -> bool {
        let Some(tab) = &self.tab else {
            return false;
        };
        let top = tab.group_of(pane).and_then(PaneGroup::top);
        tab.leaves(self.local())
            .into_iter()
            .filter(|(_, group)| group.top() == top)
            .any(|(rect, group)| {
                let hole = PaneFrame::new(rect, self.local(), self.chrome).hole;
                Presentation::of(group, hole, self.chrome.side)
                    .editor
                    .is_some()
            })
    }

    pub(crate) fn pane_cells(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let Some(tab) = &self.tab else {
            return Vec::new();
        };
        tab.leaves(self.local())
            .into_iter()
            .filter_map(|leaf| self.pane_cell(leaf, window, cx))
            .collect()
    }

    fn pane_cell(
        &self,
        (rect, group): (Rect, &PaneGroup),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let pane = group.shown()?.clone();
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let frame = PaneFrame::new(rect, self.local(), self.chrome)
            .under_tabs((rect, self.local()), self.source.joined_corners(cx));
        let laid = self.laid_in(group, &frame);
        let cell = PaneCell {
            handle: self.handle_for(&pane, (now, motion), cx),
            ring_opacity: self.rings.opacity(&pane, now, motion),
            dragging: ui::Cover::of(window, cx).read(cx).dragging(),
            on_enter: Self::enter_action((HoverSource::Cell, &pane), cx),
            on_leave: Self::leave_action((HoverSource::Cell, &pane), cx),
            on_press: Self::press_action((&pane, pressable(group, &laid, frame)), cx),
            content: self.parts((group, &laid, frame), window, cx),
            group: group.top()?.clone(),
            slot: rect,
            frame,
        };
        Some(cell.into_any_element())
    }

    fn parts(
        &self,
        leaf: (&PaneGroup, &LaidGroup, PaneFrame),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (group, laid, frame) = leaf;
        let shown = laid.shown;
        let area = frame.local();
        let sash = group
            .chat()
            .zip(shown.sash)
            .map(|(chat, at)| Self::chat_sash((chat, at), (&shown, area), cx));
        let chat = group.chat().zip(shown.chat).map(|(pane, at)| {
            let content = self.source.content(pane, window, cx);
            let at = self.seat(Some(pane), (at, None), &frame);
            faded(placed(at, pane.as_str(), content), laid.chat_opacity)
        });
        let editor = shown
            .editor
            .map(|at| self.seat(group.active_tab(), (at, shown.card), &frame))
            .map(|at| self.editor_part((group, at), window, cx));
        let bar = shown
            .tab_bar
            .zip(self.strip_for(group, cx))
            .map(|(at, strip)| placed(at, "tab-bar", strip.into_any_element()).into_any_element());
        let leaving = laid
            .leaving
            .map(|card| IdeCard::bare((Some(card), frame), "ide-leaving"));
        let parts = editor.into_iter().chain(bar).collect();
        let ide = group.top().map(|_| IdeCard {
            parts,
            ..IdeCard::bare((shown.card, frame), "ide-card")
        });
        div()
            .relative()
            .size_full()
            .children(chat)
            .children(leaving)
            .children(ide)
            .children(sash)
            .into_any_element()
    }

    fn chat_sash(
        (chat, at): (&PaneId, Rect),
        laid: (&Presentation, Rect),
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (shown, area) = laid;
        let axis = match shown.mode {
            ViewMode::Stacked => ui::Axis::Vertical,
            _ => ui::Axis::Horizontal,
        };
        let (grabbed, shown) = (chat.clone(), *shown);
        let hit = div()
            .size_full()
            .on_mouse_down(
                MouseButton::Left,
                cx.listener(move |this, event: &MouseDownEvent, _, _| {
                    this.grab_chat_sash(&grabbed, (&shown, area), event);
                }),
            )
            .child(Sash::new(chat.as_str().to_owned(), axis).on(Surface::Window));
        let name = format!("sash-{}", chat.as_str());
        placed(at, &name, hit.into_any_element()).into_any_element()
    }

    fn seat(
        &self,
        pane: Option<&PaneId>,
        part: (Rect, Option<Rect>),
        frame: &PaneFrame,
    ) -> Rect {
        if pane.is_some_and(|pane| !self.source.is_native(pane)) {
            return part.0;
        }
        let held = |rect: Rect| within(rect, frame.hole);
        let card = part.1.map(|card| frame.card_at_home(held(card)));
        radius_under((held(part.0), card), frame).clear_part(part.0)
    }

    fn editor_part(
        &self,
        (group, at): (&PaneGroup, Rect),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        if let Some(pane) = group.active_tab() {
            let content = self.editor_view(pane, window, cx);
            return placed(at, pane.as_str(), content).into_any_element();
        }
        let chat = group.chat().map_or("", PaneId::as_str);
        let content = group.chat().map_or_else(
            || gpui::Empty.into_any_element(),
            |chat| self.source.empty_editor(chat, window, cx),
        );
        placed(at, &format!("empty-{chat}"), content).into_any_element()
    }

    fn editor_view(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let content = self.source.content(pane, window, cx);
        let chrome = self.chrome_for(pane, window, cx).map(|(view, height)| {
            div()
                .absolute()
                .top_0()
                .left_0()
                .w_full()
                .h(px(height))
                .child(view)
        });
        div()
            .relative()
            .size_full()
            .child(content)
            .children(chrome)
            .into_any_element()
    }

    fn chrome_for(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<(AnyView, f32)> {
        let height = self.source.chrome_height(pane);
        if height <= 0.0 {
            return None;
        }
        self.source
            .chrome(pane, window, cx)
            .map(|view| (view, height))
    }
}

fn pressable(
    group: &PaneGroup,
    laid: &LaidGroup,
    frame: PaneFrame,
) -> PressableParts {
    let within = |at: Rect| Rect {
        x: at.x + frame.hole.x,
        y: at.y + frame.hole.y,
        ..at
    };
    [
        (laid.chat_clip, group.chat()),
        (laid.shown.editor, group.active_tab()),
    ]
    .map(|(at, pane)| at.map(within).zip(pane.cloned()))
}

fn faded(
    part: Div,
    opacity: f32,
) -> Div {
    if opacity < 1.0 {
        return part.opacity(opacity);
    }
    part
}

fn placed(
    at: Rect,
    part: &str,
    content: AnyElement,
) -> Div {
    let selector = format!("pane-part-{part}");
    div()
        .debug_selector(move || selector)
        .absolute()
        .left(px(at.x))
        .top(px(at.y))
        .w(px(at.width))
        .h(px(at.height))
        .child(content)
}

#[cfg(test)]
mod tests {
    use crate::geometry::chrome_context::ChromeContext;
    use crate::geometry::corners::Corners;
    use crate::geometry::sidebar_edge::SidebarEdge;
    use crate::host::pane_hole::PaneHole;
    use crate::layout_view::LayoutView;
    use crate::test_support::{
        FakeSource, layout_of, open, open_tab, open_with, pane_id, resting_holes,
    };
    use gpui::{Bounds, Pixels, TestAppContext};
    use layout::{Command, Edge, EditorView, Layout, Rect};

    #[gpui::test]
    fn a_chat_and_its_active_editor_tab_render_side_by_side_under_one_tab_bar(
        cx: &mut TestAppContext
    ) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let harness = open(cx, &layout);
        let cx = harness.cx;
        cx.run_until_parked();
        let chat = cx.debug_bounds("pane-part-a").expect("chat drawn");
        let editor = cx.debug_bounds("pane-part-t1").expect("editor drawn");
        let bar = cx.debug_bounds("pane-part-tab-bar").expect("tab bar drawn");
        assert!(editor.left() > chat.right(), "the editor beside the chat");
        assert_eq!(bar.left(), editor.left(), "the tab bar tops the editor");
    }

    #[gpui::test]
    fn an_open_editor_with_no_tab_draws_the_empty_editor_beside_the_chat(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        let open_editor = Command::SetEditorView {
            pane: pane_id("a"),
            view: EditorView::Open,
        };
        layout.apply(open_editor).expect("open the editor");
        let harness = open(cx, &layout);
        let cx = harness.cx;
        cx.run_until_parked();
        let chat = cx.debug_bounds("pane-part-a").expect("chat drawn");
        let empty = cx
            .debug_bounds("pane-part-empty-a")
            .expect("empty editor drawn");
        assert!(
            empty.left() > chat.right(),
            "the empty editor beside the chat"
        );
    }

    #[gpui::test]
    fn an_open_editor_with_no_tab_has_a_top_row_with_the_split_and_close_buttons(
        cx: &mut TestAppContext
    ) {
        let mut layout = layout_of("a", &[]);
        let open_editor = Command::SetEditorView {
            pane: pane_id("a"),
            view: EditorView::Open,
        };
        layout.apply(open_editor).expect("open the editor");
        let harness = open(cx, &layout);
        let cx = harness.cx;
        cx.run_until_parked();
        let bar = cx
            .debug_bounds("pane-part-tab-bar")
            .expect("the row is drawn");
        for button in ["row-button-split-a", "row-button-close-ide-a"] {
            let at = cx.debug_bounds(button).expect(button);
            assert!(bar.contains(&at.center()), "{button} sits in the row");
        }
        assert!(
            cx.debug_bounds("row-button-add-a").is_none(),
            "no + without tabs"
        );
    }

    fn click_part(
        cx: &mut gpui::VisualTestContext,
        part: &'static str,
    ) {
        let bounds = cx.debug_bounds(part).expect(part);
        cx.simulate_click(bounds.center(), gpui::Modifiers::none());
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_press_focuses_the_part_under_the_pointer_unless_it_already_has_focus(
        cx: &mut TestAppContext
    ) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let focus = |name| Command::FocusPane {
            pane: pane_id(name),
        };
        layout.apply(focus("a")).expect("the chat is focused");
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let cases = [
            ("pane-part-a", None),
            ("pane-part-t1", Some("t1")),
            ("pane-part-t1", None),
            ("pane-part-a", Some("a")),
        ];
        for (part, focused) in cases {
            click_part(cx, part);
            let sent = commands.take();
            let expected: Vec<_> = focused.map(focus).into_iter().collect();
            assert_eq!(sent, expected, "{part}");
            let applied = sent
                .into_iter()
                .try_for_each(|sent| layout.apply(sent).map(drop));
            applied.expect("the press applies");
            view.update(cx, |view, cx| view.set_tab(layout.showing("").cloned(), cx));
            cx.run_until_parked();
        }
    }

    fn shown_for(
        view: &LayoutView,
        panes: [&str; 3],
    ) -> [bool; 3] {
        panes.map(|pane| view.ide_shown(&pane_id(pane)))
    }

    #[gpui::test]
    fn the_ide_is_shown_only_while_its_group_draws_an_editor(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        let set = |view| Command::SetEditorView {
            pane: pane_id("t1"),
            view,
        };
        let steps = [
            (set(EditorView::Open), true),
            (set(EditorView::Cover), true),
            (set(EditorView::Closed), false),
        ];
        for (step, expected) in steps {
            layout.apply(step.clone()).expect("applied");
            view.update(cx, |view, cx| view.set_tab(layout.showing("").cloned(), cx));
            let shown = view.read_with(cx, |view, _| shown_for(view, ["a", "t1", "zz"]));
            assert_eq!(shown, [expected, expected, false], "{step:?}");
        }
    }

    fn inside_arc(
        (dx, dy): (f32, f32),
        r: f32,
    ) -> bool {
        dx >= r || dy >= r || (r - dx).hypot(r - dy) <= r + 0.01
    }

    fn assert_stands_inside(
        part: Bounds<Pixels>,
        hole: &PaneHole,
    ) {
        let left = f32::from(part.left()) - hole.rect.x;
        let top = f32::from(part.top()) - hole.rect.y;
        let right = hole.rect.x + hole.rect.width - f32::from(part.right());
        let bottom = hole.rect.y + hole.rect.height - f32::from(part.bottom());
        let corners = [
            ((left, top), hole.radius.top_left),
            ((right, top), hole.radius.top_right),
            ((left, bottom), hole.radius.bottom_left),
            ((right, bottom), hole.radius.bottom_right),
        ];
        let all = corners.into_iter().all(|(at, r)| inside_arc(at, r));
        assert!(all, "{part:?} runs over the rounding of {hole:?}");
    }

    fn assert_drawn_inside_its_clip(
        cx: &mut TestAppContext,
        layout: &Layout,
        pane: &'static str,
    ) {
        let source = FakeSource::starting_at_first_tab().native(pane_id(pane));
        let harness = open_with(cx, layout, source);
        let (view, cx) = (harness.view, harness.cx);
        let (content, chrome) = view.read_with(cx, |view, _| (view.local(), view.chrome));
        let tab = layout.showing("").expect("a tab");
        let web = FakeSource::starting_at_first_tab();
        let holes = resting_holes(tab, (content, chrome), &web);
        let hole = holes.iter().find(|hole| hole.pane == pane_id(pane));
        let hole = hole.expect("a web view's hole");
        assert!(hole.radius.bottom_left > 0.0, "a rounded surface: {hole:?}");
        let selector: &'static str = Box::leak(format!("pane-part-{pane}").into_boxed_str());
        assert_stands_inside(cx.debug_bounds(selector).expect("the part"), hole);
    }

    #[gpui::test]
    fn a_drawn_editor_tab_stands_clear_of_the_card_s_rounded_corners(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        assert_drawn_inside_its_clip(cx, &layout, "t1");
    }

    #[gpui::test]
    fn a_drawn_chat_in_a_split_pane_stands_clear_of_its_rounded_corners(cx: &mut TestAppContext) {
        let splits = [("b", "a", Edge::Right), ("c", "b", Edge::Bottom)];
        assert_drawn_inside_its_clip(cx, &layout_of("a", &splits), "b");
    }

    fn lone_drawn_part_origin(
        cx: &mut TestAppContext,
        joined: (f32, f32),
    ) -> gpui::Point<Pixels> {
        let source = FakeSource::starting_at_first_tab()
            .native(pane_id("a"))
            .joined(joined);
        let harness = open_with(cx, &layout_of("a", &[]), source);
        let chrome = ChromeContext {
            sidebar: SidebarEdge::Left,
            ..ChromeContext::default()
        };
        let set = |view: &mut LayoutView, cx: &mut gpui::Context<'_, LayoutView>| {
            view.set_chrome(chrome, cx);
        };
        harness.view.update(harness.cx, set);
        harness.cx.run_until_parked();
        harness
            .cx
            .debug_bounds("pane-part-a")
            .expect("drawn")
            .origin
    }

    #[gpui::test]
    fn drawn_content_under_a_merged_tab_reaches_the_squared_corner(cx: &mut TestAppContext) {
        let rounded = lone_drawn_part_origin(cx, (0.0, 0.0));
        let squared = lone_drawn_part_origin(cx, (1.0, 0.0));
        let stood_off = rounded - squared;
        assert_eq!(stood_off, gpui::point(gpui::px(6.0), gpui::px(6.0)));
    }

    #[gpui::test]
    fn the_empty_editor_stands_clear_of_the_card_s_rounded_corners(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        let open_editor = Command::SetEditorView {
            pane: pane_id("a"),
            view: EditorView::Open,
        };
        layout.apply(open_editor).expect("open the editor");
        let cx = open(cx, &layout).cx;
        let card = cx.debug_bounds("ide-card").expect("a card");
        let empty = cx
            .debug_bounds("pane-part-empty-a")
            .expect("the empty editor");
        let rect = Rect {
            x: card.left().into(),
            y: card.top().into(),
            width: card.size.width.into(),
            height: card.size.height.into(),
        };
        let radius = Corners {
            bottom_left: 16.0,
            bottom_right: 16.0,
            ..Corners::default()
        };
        let pane = pane_id("a");
        assert_stands_inside(
            empty,
            &PaneHole {
                pane,
                rect,
                clip: rect,
                radius,
                opacity: 1.0,
            },
        );
    }
}
