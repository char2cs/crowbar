use std::collections::HashSet;
use std::ops::Range;
use std::rc::Rc;

use gpui::{AnyElement, Context, IntoElement};
use sidebar::ProjectTree;
use ui::Theme;

use crate::column::overview::space::tail::tail_key::TailKey;
use crate::column::overview::space::tail::{Tail, TailLine, others_after};
use crate::panels::{VirtualRows, reason_lines};
use crate::sidebar::Sidebar;
use sidebar::VisibleRow;

impl Sidebar {
    pub(in crate::column::overview) fn tail(
        &mut self,
        ui_scale: f32,
    ) -> Rc<Tail> {
        let key = TailKey {
            spaces: self.listed(),
            active: self.data.active_project(),
            shape: self.tree.shape(),
            ui_scale,
        };
        let held = self.overview.as_ref().and_then(|view| view.tail.as_ref());
        if let Some(tail) = held.filter(|tail| tail.key == key) {
            return Rc::clone(tail);
        }
        let tail = Rc::new(self.flatten(key));
        if let Some(overview) = self.overview.as_mut() {
            overview.tail = Some(Rc::clone(&tail));
        }
        tail
    }

    fn flatten(
        &self,
        key: TailKey,
    ) -> Tail {
        let spaces = &key.spaces;
        let order = others_after(spaces, key.active.as_ref());
        let others = order.iter().filter_map(|&at| spaces.get(at));
        let mut lines = Vec::new();
        for (nth, (_, tree)) in others.enumerate() {
            self.space_lines((nth, tree), &mut lines);
        }
        lines.extend(self.host_note_lines(spaces.len()));
        Tail::new(key, order, lines)
    }

    fn space_lines(
        &self,
        (nth, tree): (usize, &ProjectTree),
        lines: &mut Vec<TailLine>,
    ) {
        lines.extend([TailLine::Gap, TailLine::Space { nth }]);
        if tree.notice.is_some() {
            lines.push(TailLine::Notice { nth });
        }
        if tree.operation.is_some() {
            lines.push(TailLine::Operation { nth });
        }
        let visible = self.tree.visible_holding(&tree.rows, &HashSet::new());
        let rows = visible.into_iter();
        lines.extend(rows.map(|visible| row_line(nth, visible, tree)));
    }

    pub(crate) fn tail_view(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let tail = self.tail(Theme::app(cx).ui_scale());
        let extents = tail.extents.clone();
        let build = cx.processor(move |this, range: Range<usize>, window, cx| {
            range
                .filter_map(|at| this.tail_line((&tail, at), window, cx))
                .collect()
        });
        VirtualRows::new(extents, build).into_any_element()
    }
}

fn row_line(
    nth: usize,
    visible: VisibleRow,
    tree: &ProjectTree,
) -> TailLine {
    let reason_lines = tree.rows.get(visible.index).map_or(0, reason_lines);
    TailLine::Row {
        nth,
        visible,
        reason_lines,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Row, RowKind};

    use crate::test_support::prelude::*;
    use crate::test_support::press;

    #[gpui::test]
    fn a_held_row_hides_its_children_until_it_is_kept(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        let parent = Row::new("far-parent", RowKind::Chat, 0, "Parent");
        let child = Row::new("far-child", RowKind::Chat, 1, "Child");
        recorder.fill("website", vec![parent, child]);
        let held = RowId::from("far-parent");
        let ask = Intent::RequestRemoval(held.clone());
        let select = |project: &str| Intent::Send(Command::SelectProject(project.into()));
        sidebar.update_in(cx, |this, window, cx| {
            this.data_changed(cx);
            this.apply(select("website"), window, cx);
            this.apply(ask, window, cx);
            this.apply(select("inv"), window, cx);
        });
        press(cx, "space-button");
        assert!(cx.debug_bounds("tail-row-far-parent").is_some());
        assert!(cx.debug_bounds("tail-row-far-child").is_none(), "held");
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::Keep(held), window, cx);
        });
        cx.run_until_parked();
        assert!(cx.debug_bounds("tail-row-far-child").is_some(), "kept");
    }
}
