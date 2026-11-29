use layout::{Command, DragSubject, Edge, PaneGroup, PaneSlot, Placement, Rect, Tab};
use protocol::PaneId;

use crate::layout_view::drag::pane_zone::PaneZone;

const PREVIEW_INSET: f32 = 4.0;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DropTarget {
    pub pane: PaneId,
    pub zone: PaneZone,
}

impl DropTarget {
    #[must_use]
    pub fn resolve(
        subject: &DragSubject,
        point: (f32, f32),
        slots: &[PaneSlot],
    ) -> Option<Self> {
        let slot = slots.iter().find(|slot| contains(slot.rect, point))?;
        let zone = match subject {
            DragSubject::File { .. } => PaneZone::Center,
            _ => PaneZone::at(point, slot.rect),
        };
        Some(Self {
            pane: slot.pane.clone(),
            zone,
        })
    }

    #[must_use]
    pub fn slots_for(
        subject: &DragSubject,
        tab: &Tab,
        bounds: Rect,
    ) -> Vec<PaneSlot> {
        let mut slots = tab.layout(bounds);
        slots.retain(|slot| {
            let group = tab.group_of(&slot.pane);
            group.is_some_and(|group| takes(group, subject))
        });
        slots
    }

    #[must_use]
    pub fn preview(
        &self,
        pane: Rect,
    ) -> Rect {
        let inner = Rect {
            x: pane.x + PREVIEW_INSET,
            y: pane.y + PREVIEW_INSET,
            width: pane.width - 2.0 * PREVIEW_INSET,
            height: pane.height - 2.0 * PREVIEW_INSET,
        };
        if self.zone == PaneZone::Center {
            return inner;
        }
        let (half_width, half_height) = (inner.width / 2.0, inner.height / 2.0);
        match self.edge() {
            Edge::Left => Rect {
                width: half_width,
                ..inner
            },
            Edge::Right => Rect {
                x: inner.x + half_width,
                width: half_width,
                ..inner
            },
            Edge::Top => Rect {
                height: half_height,
                ..inner
            },
            Edge::Bottom => Rect {
                y: inner.y + half_height,
                height: half_height,
                ..inner
            },
        }
    }

    #[must_use]
    pub fn command(
        &self,
        subject: &DragSubject,
        tab: &Tab,
    ) -> Option<Command> {
        let placement = self.placement();
        match subject {
            DragSubject::Pane(pane) if tab.pane(pane).is_some() => Some(Command::MovePane {
                pane: pane.clone(),
                placement,
            }),
            DragSubject::Pane(pane) => Some(Command::MovePaneToTab {
                pane: pane.clone(),
                to: tab.id(),
                placement: Some(placement),
            }),
            DragSubject::Chat(_) | DragSubject::Tab(_) | DragSubject::File { .. } => None,
        }
    }

    #[must_use]
    pub fn edge(&self) -> Edge {
        self.zone.edge()
    }

    #[must_use]
    pub fn placement(&self) -> Placement {
        Placement {
            target: self.pane.clone(),
            edge: self.edge(),
        }
    }
}

fn takes(
    group: &PaneGroup,
    subject: &DragSubject,
) -> bool {
    match subject {
        DragSubject::Pane(dragged) => !group.contains(dragged),
        DragSubject::File { .. } => group.chat().is_some(),
        DragSubject::Chat(_) | DragSubject::Tab(_) => true,
    }
}

fn contains(
    rect: Rect,
    (x, y): (f32, f32),
) -> bool {
    x >= rect.x && x < rect.x + rect.width && y >= rect.y && y < rect.y + rect.height
}

#[cfg(test)]
mod tests {
    use layout::{Command, DragSubject, Edge, Placement, Rect, TabId};

    use super::*;
    use crate::test_support::{editor, layout_of, open_tab, pane_id};
    use protocol::PaneTypeId;

    const CONTENT: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 806.0,
        height: 400.0,
    };

    fn two_panes() -> layout::Layout {
        layout_of("a", &[("b", "a", Edge::Right)])
    }

    #[test]
    fn a_point_over_the_left_edge_of_pane_b_targets_b_on_its_left() {
        let layout = two_panes();
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        let subject = DragSubject::Pane(pane_id("c"));
        let target = DropTarget::resolve(&subject, (410.0, 200.0), &slots).expect("target");
        assert_eq!(
            target,
            DropTarget {
                pane: pane_id("b"),
                zone: PaneZone::Left,
            },
            "b left"
        );
    }

    #[test]
    fn a_view_tab_targets_the_pane_under_it_like_a_chat() {
        let layout = two_panes();
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        let subject = DragSubject::Tab(TabId(2));
        let target = DropTarget::resolve(&subject, (100.0, 200.0), &slots);
        let expected = DropTarget {
            pane: pane_id("a"),
            zone: PaneZone::Center,
        };
        assert_eq!(target, Some(expected), "the centre of a adds on its right");
    }

    #[test]
    fn a_chat_row_targets_the_pane_under_it_like_an_unopened_chat() {
        let layout = two_panes();
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        let subject = DragSubject::Chat("t1".into());
        let target = DropTarget::resolve(&subject, (600.0, 200.0), &slots).expect("target");
        assert_eq!(
            target,
            DropTarget {
                pane: pane_id("b"),
                zone: PaneZone::Center,
            },
            "the centre of b adds beside it, to the right"
        );
    }

    #[test]
    fn a_file_targets_the_whole_pane_under_it_even_at_its_edge() {
        let layout = two_panes();
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        let subject = DragSubject::File {
            path: "src/a.rs".into(),
            chat: "t1".into(),
        };
        let target = DropTarget::resolve(&subject, (410.0, 200.0), &slots);
        let expected = DropTarget {
            pane: pane_id("b"),
            zone: PaneZone::Center,
        };
        assert_eq!(target, Some(expected), "b's left edge still opens in b");
    }

    #[test]
    fn a_point_over_the_sash_hits_nothing() {
        let layout = two_panes();
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        let subject = DragSubject::Pane(pane_id("c"));
        assert_eq!(
            DropTarget::resolve(&subject, (403.0, 200.0), &slots),
            None,
            "sash gap"
        );
    }

    #[test]
    fn the_centre_of_an_open_pane_previews_all_of_it_though_the_chat_lands_right() {
        let pane = Rect {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 200.0,
        };
        let target = DropTarget {
            pane: pane_id("a"),
            zone: PaneZone::Center,
        };
        let expected = Rect {
            x: 4.0,
            y: 4.0,
            width: 392.0,
            height: 192.0,
        };
        assert_eq!(target.preview(pane), expected, "the whole pane, inset 4px");
        assert_eq!(target.placement().edge, Edge::Right, "lands on the right");
    }

    #[test]
    fn every_edge_previews_the_half_it_will_take() {
        let pane = Rect {
            x: 0.0,
            y: 0.0,
            width: 108.0,
            height: 108.0,
        };
        let rect = |x, y, width, height| Rect {
            x,
            y,
            width,
            height,
        };
        let cases = [
            (PaneZone::Left, rect(4.0, 4.0, 50.0, 100.0)),
            (PaneZone::Right, rect(54.0, 4.0, 50.0, 100.0)),
            (PaneZone::Top, rect(4.0, 4.0, 100.0, 50.0)),
            (PaneZone::Bottom, rect(4.0, 54.0, 100.0, 50.0)),
        ];
        for (zone, expected) in cases {
            assert_eq!(target_on(zone).preview(pane), expected, "{zone:?}");
        }
    }

    fn target_on(zone: PaneZone) -> DropTarget {
        DropTarget {
            pane: pane_id("a"),
            zone,
        }
    }

    #[test]
    fn a_chat_row_has_no_pane_to_command_with_yet() {
        let layout = two_panes();
        let tab = layout.showing("").expect("tab");
        let target = target_on(PaneZone::Left);
        assert_eq!(
            target.command(&DragSubject::Chat("t1".into()), tab),
            None,
            "the owner builds the pane"
        );
        assert_eq!(
            target.placement(),
            Placement {
                target: pane_id("a"),
                edge: Edge::Left
            },
            "placement"
        );
    }

    #[test]
    fn dropping_a_pane_of_the_same_tab_moves_it() {
        let layout = two_panes();
        let tab = layout.showing("").expect("tab");
        let target = DropTarget {
            pane: pane_id("b"),
            zone: PaneZone::Top,
        };
        let command = target
            .command(&DragSubject::Pane(pane_id("a")), tab)
            .expect("command");
        let placement = Placement {
            target: pane_id("b"),
            edge: Edge::Top,
        };
        assert_eq!(
            command,
            Command::MovePane {
                pane: pane_id("a"),
                placement
            }
        );
    }

    #[test]
    fn dropping_a_pane_of_another_tab_moves_it_into_this_tab() {
        let layout = two_panes();
        let tab = layout.showing("").expect("tab");
        let target = DropTarget {
            pane: pane_id("b"),
            zone: PaneZone::Right,
        };
        let command = target
            .command(&DragSubject::Pane(pane_id("zzz")), tab)
            .expect("command");
        let placement = Some(Placement {
            target: pane_id("b"),
            edge: Edge::Right,
        });
        assert_eq!(
            command,
            Command::MovePaneToTab {
                pane: pane_id("zzz"),
                to: tab.id(),
                placement
            }
        );
    }

    #[test]
    fn the_command_of_a_pane_drop_applies_to_the_model() {
        let mut layout = two_panes();
        let tab = layout.showing("").expect("tab").clone();
        let target = target_on(PaneZone::Bottom);
        let command = target
            .command(&DragSubject::Pane(pane_id("b")), &tab)
            .expect("command");
        layout.apply(command).expect("applies");
        let slots = layout.showing("").expect("tab").layout(CONTENT);
        assert_eq!(slots.len(), 2, "both panes after the drop");
    }

    fn chat_with_an_ide_tab_beside_a_chat() -> layout::Layout {
        let mut layout = two_panes();
        layout.apply(focus_on("a")).expect("a is focused");
        open_tab(&mut layout, "t1");
        layout
    }

    fn focus_on(name: &str) -> Command {
        Command::FocusPane {
            pane: pane_id(name),
        }
    }

    fn dropped_at(
        layout: &layout::Layout,
        subject: &DragSubject,
        x: f32,
    ) -> Option<PaneId> {
        let tab = layout.showing("").expect("tab");
        let slots = DropTarget::slots_for(subject, tab, CONTENT);
        DropTarget::resolve(subject, (x, 200.0), &slots).map(|target| target.pane)
    }

    #[test]
    fn a_dragged_chat_has_no_drop_slot_in_its_own_group() {
        let cases = [
            ("its IDE tab shown, over its group", "t1", 100.0, None),
            ("its IDE tab shown, over the other", "t1", 600.0, Some("b")),
            ("the chat shown, over its group", "a", 100.0, None),
            ("the chat shown, over the other", "a", 600.0, Some("b")),
        ];
        for (name, shown, x, expected) in cases {
            let mut layout = chat_with_an_ide_tab_beside_a_chat();
            layout.apply(focus_on(shown)).expect("shown");
            let subject = DragSubject::Pane(pane_id("a"));
            let found = dropped_at(&layout, &subject, x);
            assert_eq!(found, expected.map(pane_id), "{name}");
        }
    }

    #[test]
    fn a_file_drops_only_onto_a_group_with_a_chat() {
        let cases = [
            ("a group with a chat", 100.0, Some("a")),
            ("a group without one", 600.0, None),
        ];
        for (name, x, expected) in cases {
            let subject = DragSubject::File {
                path: "src/a.rs".into(),
                chat: "t1".into(),
            };
            let found = dropped_at(&chat_beside_settings(), &subject, x);
            assert_eq!(found, expected.map(pane_id), "{name}");
        }
    }

    fn chat_beside_settings() -> layout::Layout {
        let mut layout = layout_of("a", &[]);
        let mut instance = editor("s");
        instance.type_id = PaneTypeId::new(PaneTypeId::SETTINGS).expect("valid type");
        let beside = Placement {
            target: pane_id("a"),
            edge: Edge::Right,
        };
        let open = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: Some(beside),
        };
        layout.apply(open).expect("Settings beside a");
        layout
    }
}
