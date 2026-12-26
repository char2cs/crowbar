use crate::shell_command::ShellCommand;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Bound {
    Shell(ShellCommand),
    Extension(String),
}

impl Bound {
    pub(crate) fn id(&self) -> &str {
        match self {
            Self::Shell(command) => command.id(),
            Self::Extension(id) => id,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_binding_names_the_command_it_runs() {
        let cases = [
            (Bound::Shell(ShellCommand::NewTab), "tabs.new"),
            (
                Bound::Extension("git.showChanges".to_owned()),
                "git.showChanges",
            ),
        ];
        for (bound, id) in cases {
            assert_eq!(bound.id(), id);
        }
    }
}
