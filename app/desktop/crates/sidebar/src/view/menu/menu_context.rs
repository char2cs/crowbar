use crate::session::{MoveTarget, PaneFocus, RowActions, RowId};

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct MenuContext {
    pub targets: Vec<MoveTarget>,
    pub running: Option<String>,
}

impl MenuContext {
    pub fn of(
        data: &(impl RowActions + PaneFocus + ?Sized),
        row: &RowId,
    ) -> Self {
        let mut agents = data.running_agents().into_iter();
        Self {
            targets: data.move_targets(row),
            running: agents
                .find(|agent| &agent.row == row)
                .map(|agent| agent.title),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn a_row_with_nowhere_to_go_and_no_agent_brings_nothing_to_its_menu() {
        let of = |row: &str| MenuContext::of(&DemoShell::reference(), &RowId::from(row));
        assert_eq!(of("chat"), MenuContext::default());
    }
}
