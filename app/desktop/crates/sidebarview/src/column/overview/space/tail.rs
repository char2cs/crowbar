mod building;
mod tail_key;
mod tail_line;
mod tail_row;

pub(in crate::column::overview) use tail_line::TailLine;

use std::collections::HashMap;

use sidebar::{Project, ProjectId, ProjectTree, Row};

use crate::column::overview::space::tail::tail_key::TailKey;
use crate::panels::Extents;

type Settled = HashMap<usize, Vec<Row>>;

#[derive(Debug)]
pub(in crate::column::overview) struct Tail {
    key: TailKey,
    order: Vec<usize>,
    settled: Settled,
    lines: Vec<TailLine>,
    extents: Extents,
}

impl Tail {
    fn new(
        key: TailKey,
        (order, settled): (Vec<usize>, Settled),
        lines: Vec<TailLine>,
    ) -> Self {
        Self {
            extents: Extents::Stacked(tops_of(&lines, key.fit.ui_scale).into()),
            key,
            order,
            settled,
            lines,
        }
    }

    fn space(
        &self,
        nth: usize,
    ) -> Option<&(Project, ProjectTree)> {
        self.key.spaces.get(*self.order.get(nth)?)
    }

    fn row(
        &self,
        nth: usize,
        index: usize,
    ) -> Option<(&Project, &Row)> {
        let (project, tree) = self.space(nth)?;
        let rows = self.settled.get(&nth).unwrap_or(&tree.rows);
        Some((project, rows.get(index)?))
    }

    pub(in crate::column::overview) fn height(&self) -> f32 {
        self.extents.height()
    }
}

fn others_after(
    spaces: &[(Project, ProjectTree)],
    active: Option<&ProjectId>,
) -> Vec<usize> {
    let count = spaces.len();
    let at = spaces
        .iter()
        .position(|(project, _)| Some(&project.id) == active);
    let Some(at) = at else {
        return (0..count).collect();
    };
    (at + 1..count).chain(0..at).collect()
}

fn tops_of(
    lines: &[TailLine],
    ui_scale: f32,
) -> Vec<f32> {
    let after = lines.iter().scan(0.0, |top, line| {
        *top += line.height(ui_scale);
        Some(*top)
    });
    std::iter::once(0.0).chain(after).collect()
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, SpaceList as _};

    use super::*;

    type Case = (Option<&'static str>, &'static [usize]);

    fn spaces() -> Vec<(Project, ProjectTree)> {
        let projects = DemoShell::rich().projects().into_iter();
        projects
            .map(|project| (project, ProjectTree::default()))
            .collect()
    }

    #[test]
    fn the_others_follow_the_current_one_and_wrap() {
        const CASES: [Case; 4] = [
            (Some("inv"), &[1, 2]),
            (Some("website"), &[2, 0]),
            (Some("api"), &[0, 1]),
            (None, &[0, 1, 2]),
        ];
        for (active, wanted) in CASES {
            let active = active.map(ProjectId::from);
            assert_eq!(others_after(&spaces(), active.as_ref()), wanted);
        }
    }

    #[test]
    fn each_line_starts_where_the_ones_above_end() {
        let lines = [TailLine::Gap, TailLine::Space { nth: 0 }, TailLine::Gap];
        assert_eq!(tops_of(&lines, 1.0), [0.0, 6.0, 46.0, 52.0]);
    }
}
