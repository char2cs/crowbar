use std::time::Instant;

use gpui::App;
use layout::TabId;
use ui::Motion;

use crate::gesture::{DragSession, Stance};
use crate::strip_facts::span::Span;
use crate::strip_facts::strip_metrics::{BODY_INSET, as_float, body_width, slot_width};
use crate::tab::{FLARE, ShellLook, TabView, joins_pane};
use crate::tab_bar::motion::easing::merge_ease::MergeEase;
use crate::tab_bar::slots::standing::Standing;
use crate::tab_bar::{TabBar, position};

impl TabBar {
    #[must_use]
    pub fn edge_merge(
        &self,
        cx: &App,
    ) -> (f32, f32) {
        self.merged(((self.clock)(), Motion::of(cx)))
    }

    pub(crate) fn merged(
        &self,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        self.merge
            .map_or((0.0, 0.0), |ease| ease.shown(self.touching(at), at))
    }

    pub(crate) fn merge_of(
        &self,
        tab: TabId,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        if self.active != Some(tab) || self.joined().is_none() {
            return (0.0, 0.0);
        }
        let (left, right) = self.merged(at);
        let (near_left, near_right) = self.touching(at);
        let touched = |near: f32| f32::from(u8::from(near > 0.0));
        (left * touched(near_left), right * touched(near_right))
    }

    pub(crate) fn follow_merge(
        &mut self,
        at: (Instant, Motion),
    ) {
        if self.row.size.width <= gpui::px(0.0) || self.tabs.is_empty() {
            self.merge = None;
            return;
        }
        let seen = (self.standing(), self.touching(at));
        self.merge
            .get_or_insert_with(|| MergeEase::resting(seen.0, seen.1))
            .follow(seen, at);
    }

    fn joined(&self) -> Option<(usize, &TabView)> {
        let index = position(&self.tabs, self.active?)?;
        let tab = self.tabs.get(index)?;
        let joins = self.look_of(index) == ShellLook::Active && joins_pane(tab.members.len());
        joins.then_some((index, tab))
    }

    fn standing(&self) -> Standing {
        let joined = self.joined();
        Standing {
            tab: joined.map(|(_, tab)| tab.id),
            index: joined.map_or(0, |(index, _)| index),
            tabs: self.tabs.len(),
            sidebar: self.sidebar,
            stance: joined
                .and_then(|(_, tab)| self.holding(tab.id))
                .map_or(Stance::Seated, DragSession::stance),
        }
    }

    fn touching(
        &self,
        at: (Instant, Motion),
    ) -> (f32, f32) {
        let Some((index, tab)) = self.joined() else {
            return (0.0, 0.0);
        };
        let held = self.holding(tab.id).filter(|drag| !drag.out);
        let body = held.map_or_else(
            || self.seated_body((index, tab.id), at),
            |drag| self.held_body(drag).0,
        );
        let width = f32::from(self.row.size.width);
        (
            reach(body.x, body.end()),
            reach(width - body.end(), width - body.x),
        )
    }

    fn seated_body(
        &self,
        (index, tab): (usize, TabId),
        at: (Instant, Motion),
    ) -> Span {
        let strip = f32::from(self.strip_left() - self.row.origin.x);
        let slot = slot_width(self.tabs.len(), self.strip_width());
        let moved = f32::from(self.scroll.offset().x) + self.shift(index, tab, at);
        let left = strip + as_float(index) * slot + moved + BODY_INSET;
        let x = left.max(strip + BODY_INSET);
        let end = (left + body_width(slot)).min(strip + self.strip_width() - BODY_INSET);
        Span { x, width: end - x }
    }
}

fn reach(
    near: f32,
    far: f32,
) -> f32 {
    if far <= FLARE {
        return 0.0;
    }
    1.0 - (near.max(0.0) / FLARE).min(1.0)
}

#[cfg(test)]
#[path = "edge_merge_test.rs"]
mod tests;
