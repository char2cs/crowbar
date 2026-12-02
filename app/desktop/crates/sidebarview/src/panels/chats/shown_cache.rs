use std::collections::{HashMap, HashSet};
use std::rc::Rc;

use sidebar::{Editing, ProjectId, Row, RowId, Shown, TreeShape};

use crate::panels::chats::Listed;
use crate::sidebar::Sidebar;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Draft {
    pub(crate) slot: usize,
    pub(crate) owner: usize,
}

#[derive(Debug, PartialEq, Eq)]
pub(crate) enum Line {
    Row(usize),
    Draft,
}

struct ShownKey {
    listed: Listed,
    shape: TreeShape,
    held: HashSet<RowId>,
    draft: Option<RowId>,
}

impl ShownKey {
    fn matches(
        &self,
        other: &Self,
    ) -> bool {
        Rc::ptr_eq(&self.listed, &other.listed)
            && self.shape == other.shape
            && self.held == other.held
            && self.draft == other.draft
    }
}

pub(crate) struct ShownRows {
    key: ShownKey,
    pub(crate) space: usize,
    pub(crate) shown: Shown,
    pub(crate) draft: Option<Draft>,
}

impl ShownRows {
    pub(crate) fn rows(&self) -> &[Row] {
        let space = self.key.listed.get(self.space);
        space.map_or(&[], |(_, tree)| tree.rows.as_slice())
    }

    pub(crate) fn lines(&self) -> usize {
        self.shown.len() + usize::from(self.draft.is_some())
    }

    pub(crate) fn at(
        &self,
        line: usize,
    ) -> Option<Line> {
        if line >= self.lines() {
            return None;
        }
        let Some(slot) = self.draft.as_ref().map(|draft| draft.slot) else {
            return Some(Line::Row(line));
        };
        match line.cmp(&slot) {
            std::cmp::Ordering::Less => Some(Line::Row(line)),
            std::cmp::Ordering::Equal => Some(Line::Draft),
            std::cmp::Ordering::Greater => Some(Line::Row(line - 1)),
        }
    }

    pub(crate) fn line_of(
        &self,
        position: usize,
    ) -> usize {
        let before = self
            .draft
            .as_ref()
            .is_some_and(|draft| draft.slot <= position);
        position + usize::from(before)
    }

    pub(crate) fn row_at(
        &self,
        position: usize,
    ) -> Option<&Row> {
        self.rows().get(self.shown.index(position)?)
    }
}

#[derive(Default)]
pub(crate) struct ShownCache(HashMap<ProjectId, Rc<ShownRows>>);

impl Sidebar {
    pub(crate) fn shown_rows(
        &mut self,
        project: &ProjectId,
        held: HashSet<RowId>,
    ) -> Option<Rc<ShownRows>> {
        let listed = self.listed();
        let space = listed
            .iter()
            .position(|(listed, _)| &listed.id == project)?;
        let key = ShownKey {
            listed,
            shape: self.tree.shape(),
            held,
            draft: self.draft_owner(),
        };
        if let Some(kept) = self
            .shown
            .0
            .get(project)
            .filter(|kept| kept.key.matches(&key))
        {
            return Some(Rc::clone(kept));
        }
        let rows = &key.listed.get(space)?.1.rows;
        let shown = self.tree.shown(rows, &key.held);
        let draft = key
            .draft
            .as_ref()
            .and_then(|owner| draft_slot(rows, &shown, owner));
        let built = Rc::new(ShownRows {
            key,
            space,
            shown,
            draft,
        });
        self.shown
            .0
            .retain(|_, kept| Rc::ptr_eq(&kept.key.listed, &built.key.listed));
        self.shown.0.insert(project.clone(), Rc::clone(&built));
        Some(built)
    }

    fn draft_owner(&self) -> Option<RowId> {
        let Editing::Drafting(owner) = self.tree.editing() else {
            return None;
        };
        let opened = self.inline.as_ref().is_some_and(|edit| &edit.row == owner);
        opened.then(|| owner.clone())
    }
}

fn draft_slot(
    rows: &[Row],
    shown: &Shown,
    owner: &RowId,
) -> Option<Draft> {
    let index = rows.iter().position(|row| &row.id == owner)?;
    let depth = rows.get(index)?.depth;
    let first = shown.position(index)? + 1;
    let past = |at: &usize| {
        let row = shown.index(*at).and_then(|index| rows.get(index));
        row.is_some_and(|row| row.depth <= depth)
    };
    let slot = (first..shown.len()).find(past).unwrap_or(shown.len());
    Some(Draft { slot, owner: index })
}
