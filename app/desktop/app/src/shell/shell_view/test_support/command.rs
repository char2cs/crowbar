use keymap::ShellCommand;

use crate::shell::shell_view::test_support::opened::Opened;

pub(in crate::shell::shell_view) fn keys_of(command: ShellCommand) -> String {
    let chord = command.default_chord();
    let (modifiers, key) = chord.rsplit_once('+').unwrap_or(("", chord));
    modifiers
        .split('+')
        .filter(|modifier| !modifier.is_empty())
        .map(|modifier| match modifier {
            "mod" => "secondary",
            other => other,
        })
        .chain([key])
        .collect::<Vec<_>>()
        .join("-")
}

pub(in crate::shell::shell_view) fn run(
    opened: &mut Opened,
    command: ShellCommand,
) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.run_shell_command(command, window, cx);
    });
    opened.window.run_until_parked();
}

pub(in crate::shell::shell_view) fn review_command() -> keymap::ExtensionCommand {
    keymap::ExtensionCommand {
        extension: "git".to_owned(),
        id: "git.openReview".to_owned(),
        chord: String::new(),
        opens: Some(keymap::Opens::IdeTab("review".to_owned())),
    }
}

pub(in crate::shell::shell_view) fn run_extension(
    opened: &mut Opened,
    command: &keymap::ExtensionCommand,
) {
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        shell.run_extension_command(command, cx);
    });
    opened.window.run_until_parked();
}
