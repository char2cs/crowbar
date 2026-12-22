use crate::session::chats::RowId;
use crate::session::command::{Command, Stakes};

const KILL_BODY: &str =
    "It stops now, even mid-turn. The conversation is kept and resumes when reopened.";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Question {
    pub title: String,
    pub body: String,
    pub cancel: &'static str,
    pub confirm: &'static str,
    pub stakes: Stakes,
    pub command: Command,
}

impl Question {
    pub fn kill(
        row: RowId,
        title: &str,
    ) -> Self {
        Self {
            title: format!("Kill the agent on “{title}”?"),
            body: KILL_BODY.to_owned(),
            cancel: "Keep running",
            confirm: "Kill agent",
            stakes: Stakes::Destructive,
            command: Command::KillAgent(row),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_kill_question_names_its_subject_and_sends_its_command() {
        let row = RowId::from("r");
        let kill = Question::kill(row.clone(), "Refactor");
        assert_eq!(kill.title, "Kill the agent on “Refactor”?");
        assert!(kill.body.starts_with("It stops now, even mid-turn."));
        assert_eq!(kill.command, Command::KillAgent(row));
        assert_eq!(
            (kill.cancel, kill.confirm, kill.stakes),
            ("Keep running", "Kill agent", Stakes::Destructive)
        );
    }
}
