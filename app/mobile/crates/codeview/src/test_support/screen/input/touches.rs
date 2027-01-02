use std::time::Duration;

use gpui::{
    LongPressEvent, Modifiers, Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, point, px,
};
use sheet::{Frame, HeldRow, Phase, Request};
use stage::Reach;
use ui::{PartRole, PartState, ReadPart, Readout, Surface, Theme};

use crate::test_support::screen::Screen;

const REST: Duration = Duration::from_secs(3);
const REACH: f32 = 40.0;

impl Screen<'_> {
    pub(crate) fn tabs(&mut self) -> Vec<String> {
        self.names()
    }

    pub(crate) fn selected(&mut self) -> Option<String> {
        self.come_to_rest();
        let parts = self.parts();
        let mut tabs = parts.iter().filter(|part| part.role == PartRole::Tab);
        let shown = tabs.find(|tab| tab.is(PartState::Selected))?;
        Some(name_in(&shown.label))
    }

    pub(crate) fn press(
        &mut self,
        id: &str,
    ) {
        let at = self.middle_of(id);
        self.tap((at.x.into(), at.y.into()));
    }

    pub(crate) fn tap(
        &mut self,
        (x, y): (f32, f32),
    ) {
        let at = point(px(x), px(y));
        self.cx.simulate_click(at, Modifiers::default());
        self.settle();
    }

    pub(crate) fn show_tab(
        &mut self,
        name: &str,
    ) {
        let pane = self.pane_named(name);
        self.workspace
            .update(self.cx, |workspace, cx| workspace.select(&pane, cx));
        self.settle();
    }

    pub(crate) fn come_to_rest(&mut self) {
        self.settle();
        self.cx.executor().advance_clock(REST);
        self.settle();
        self.settle();
    }

    pub(crate) fn frame_of(
        &mut self,
        id: &str,
    ) -> Frame {
        let frame = self.part(id).frame;
        Frame {
            x: frame.origin.x.into(),
            y: frame.origin.y.into(),
            width: frame.size.width.into(),
            height: frame.size.height.into(),
        }
    }

    pub(crate) fn words_of(
        &mut self,
        id: &str,
    ) -> String {
        self.part(id).label.to_string()
    }

    pub(crate) fn is_seen(
        &mut self,
        id: &str,
    ) -> bool {
        self.parts().iter().any(|part| is_named(part, id))
    }

    pub(crate) fn hold(
        &mut self,
        id: &str,
        (across, along): (f32, f32),
    ) {
        let frame = self.part(id).frame;
        let at = frame.origin + point(frame.size.width * across, frame.size.height * along);
        self.long_press(at);
    }

    pub(in crate::test_support::screen) fn long_press(
        &mut self,
        at: Point<Pixels>,
    ) {
        for phase in [TouchPhase::Started, TouchPhase::Ended] {
            self.cx.simulate_event(long_press(phase, at));
        }
        self.settle();
    }

    pub(crate) fn held_at(
        &mut self,
        id: &str,
    ) -> Option<HeldRow> {
        let at = self.middle_of(id);
        let code = self.stand.read_with(self.cx, |stand, _| stand.code.clone());
        code.read_with(self.cx, |code, cx| code.row_at(at, cx))
    }

    pub(crate) fn carry(
        &mut self,
        id: &str,
        onto: &str,
        phase: Phase,
    ) -> Option<Request> {
        let at = self.middle_of(onto);
        let code = self.stand.read_with(self.cx, |stand, _| stand.code.clone());
        let reply = code.update(self.cx, |code, cx| code.carry(id, (at, phase), cx));
        self.settle();
        reply
    }

    pub(crate) fn reach_in_code(&mut self) -> (Reach, Reach) {
        let at = self.middle_of_code();
        let code = self.stand.read_with(self.cx, |stand, _| stand.code.clone());
        code.read_with(self.cx, |code, cx| code.reach(at, cx))
    }

    pub(crate) fn scroll_tabs(
        &mut self,
        by: f32,
    ) {
        let end = self.middle_of("new tab");
        self.scroll(point(end.x - px(REACH), end.y), (by, 0.0));
    }

    pub(crate) fn ends_of_the_pill(&mut self) -> Option<(f32, f32)> {
        let height = self.part("new tab").frame.size.height;
        let (card, scale, quads) = self.cx.update(|window, cx| {
            let card = Theme::of(window, cx).palette(Surface::Window).card();
            (card, window.scale_factor(), window.painted_quads())
        });
        let mut quads = quads.into_iter().filter(|quad| {
            let is_flat = quad.bounds.size.height <= height.scale(scale);
            is_flat && quad.background.as_solid() == Some(card)
        });
        let pill = quads.next()?.bounds;
        let ends = [pill.left(), pill.right()].map(|end| end.as_f32() / scale);
        Some(ends.into())
    }

    pub(crate) fn scroll_code(
        &mut self,
        by: (f32, f32),
    ) {
        let at = self.middle_of_code();
        self.scroll(at, by);
    }

    pub(crate) fn hold_in_code(&mut self) {
        let at = self.middle_of_code();
        self.long_press(at);
    }

    pub(crate) fn tap_in_code(&mut self) {
        let at = self.middle_of_code();
        self.cx.simulate_click(at, Modifiers::default());
        self.settle();
    }

    pub(in crate::test_support::screen) fn scroll(
        &mut self,
        position: Point<Pixels>,
        (across, along): (f32, f32),
    ) {
        self.cx.simulate_event(ScrollEvent {
            position,
            delta: ScrollDelta::Pixels(point(px(across), px(along))),
            ..ScrollEvent::default()
        });
        self.settle();
    }

    pub(in crate::test_support::screen) fn parts(&mut self) -> Vec<ReadPart> {
        self.cx.update(Readout::of)
    }

    fn middle_of_code(&mut self) -> Point<Pixels> {
        let place = self.place_of_code();
        point(
            px(place.x + place.width / 2.0),
            px(place.y + place.height / 2.0),
        )
    }

    pub(crate) fn middle_of(
        &mut self,
        id: &str,
    ) -> Point<Pixels> {
        self.part(id).frame.center()
    }

    pub(crate) fn part(
        &mut self,
        id: &str,
    ) -> ReadPart {
        let parts = self.parts();
        let found = parts.iter().find(|part| is_named(part, id)).cloned();
        found.unwrap_or_else(|| panic!("{id} is not among {parts:#?}"))
    }
}

fn name_in(words: &str) -> String {
    words.split(", ").next().unwrap_or_default().to_owned()
}

fn is_named(
    part: &ReadPart,
    id: &str,
) -> bool {
    if let Some(name) = id.strip_prefix("tab ") {
        return part.role == PartRole::Tab && name_in(&part.label) == name;
    }
    if let Some(name) = id.strip_prefix("close ") {
        return part.label.as_ref() == format!("Close {name}");
    }
    part.id.eq_ignore_ascii_case(id)
}

const fn long_press(
    phase: TouchPhase,
    at: Point<Pixels>,
) -> LongPressEvent {
    LongPressEvent {
        phase,
        start_position: at,
        position: at,
    }
}
