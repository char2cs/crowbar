use std::collections::{HashMap, HashSet};

use sidebar::{ProjectId, Row, RowId};

#[derive(Default)]
pub(crate) struct Arrivals {
    met: HashMap<ProjectId, HashSet<RowId>>,
}

impl Arrivals {
    pub(crate) fn arrived<'a>(
        &mut self,
        project: &ProjectId,
        rows: &'a [Row],
        current: Option<&RowId>,
    ) -> Option<&'a RowId> {
        let Some(met) = self.met.get_mut(project) else {
            let listed = rows.iter().map(|row| row.id.clone()).collect();
            self.met.insert(project.clone(), listed);
            return None;
        };
        let current = current.filter(|current| !met.contains(*current))?;
        let row = rows.iter().find(|row| &row.id == current)?;
        met.insert(row.id.clone());
        Some(&row.id)
    }
}

#[cfg(test)]
mod tests {
    use sidebar::RowKind;

    use super::*;

    fn rows(ids: &[&str]) -> Vec<Row> {
        ids.iter()
            .map(|id| Row::new(*id, RowKind::Chat, 0, *id))
            .collect()
    }

    type Case = (
        &'static str,
        &'static [&'static str],
        &'static str,
        Option<&'static str>,
    );

    const CASES: [Case; 3] = [
        (
            "a row made since the first listing",
            &["a", "b"],
            "b",
            Some("b"),
        ),
        ("a row the first listing held", &["a"], "a", None),
        ("a current row that is not listed yet", &["a"], "b", None),
    ];

    #[test]
    fn a_row_arrives_when_it_is_first_current_after_the_first_listing() {
        let project = ProjectId::from("p");
        for (name, listed, current, wanted) in CASES {
            let mut arrivals = Arrivals::default();
            arrivals.arrived(&project, &rows(&["a"]), None);
            let listed = rows(listed);
            let found = arrivals.arrived(&project, &listed, Some(&RowId::from(current)));
            assert_eq!(found.map(RowId::as_str), wanted, "{name}");
            let again = arrivals.arrived(&project, &listed, Some(&RowId::from(current)));
            assert_eq!(again, None, "{name}: only once");
        }
    }
}
