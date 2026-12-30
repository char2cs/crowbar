use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::command::pin_commands::group_of;
use crate::layout::Layout;
use crate::layout::command::Command;

pub(crate) fn execute(
    layout: &mut Layout,
    command: Command,
) -> Result<()> {
    match command {
        Command::FixPane { pane } => fix(layout, &pane),
        Command::UnfixPane { pane } => unfix(layout, &pane),
        _ => Ok(()),
    }
}

fn fix(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    let group = group_of(layout, pane)?;
    let Some(chat) = group.chat() else {
        return Err(Error::NotAChat(pane.clone()));
    };
    if chat == pane {
        return Err(Error::ChatIsNotATab(pane.clone()));
    }
    if let Some(other) = group.fixed().filter(|fixed| *fixed != pane) {
        return Err(Error::Fixed(other.clone()));
    }
    group.fix(pane);
    Ok(())
}

fn unfix(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    group_of(layout, pane)?.unfix(pane);
    Ok(())
}

#[cfg(test)]
mod tests {
    use protocol::PaneTypeId;

    use crate::error::Error;
    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::layout::tab::pane_instance::PaneInstance;
    use crate::layout::tree::edge::Edge;
    use crate::test_support::fixed_fixtures::{fix, group_of, strip, with_fixed_b};
    use crate::test_support::group_fixtures::{apply, fixture};
    use crate::test_support::tab_fixtures::{at, editor, id};

    fn unfix(name: &str) -> Command {
        Command::UnfixPane { pane: id(name) }
    }

    fn pin(name: &str) -> Command {
        Command::PinPane { pane: id(name) }
    }

    #[test]
    fn fixing_puts_the_tab_first_and_pinned_without_changing_what_is_shown() {
        let cases = [
            ("a loose one", vec![fix("b")], "=b a c"),
            ("behind a pinned one", vec![pin("c"), fix("b")], "=b [c] a"),
            (
                "a pinned one",
                vec![pin("c"), pin("b"), fix("b")],
                "=b [c] a",
            ),
            ("twice", vec![fix("b"), fix("b")], "=b a c"),
            ("released", vec![fix("b"), unfix("b")], "b a c"),
            (
                "released behind the pinned ones",
                vec![pin("c"), fix("b"), unfix("b")],
                "[c] b a",
            ),
            ("releasing a loose one", vec![unfix("a")], "a b c"),
            (
                "another after release",
                vec![fix("b"), unfix("b"), fix("c")],
                "=c b a",
            ),
        ];
        for (name, commands, expected) in cases {
            let mut layout = fixture();
            apply_all(&mut layout, commands);
            assert_eq!(strip(&layout), expected, "{name}");
            assert_eq!(
                group_of(&layout, "A").active_tab(),
                Some(&id("c")),
                "{name}"
            );
        }
    }

    fn apply_all(
        layout: &mut crate::layout::Layout,
        commands: Vec<Command>,
    ) {
        for command in commands {
            apply(layout, command);
        }
    }

    #[test]
    fn what_cannot_be_fixed_or_released_is_refused() {
        let cases = [
            ("a second one", fix("c"), Error::Fixed(id("b"))),
            ("a chat", fix("D"), Error::ChatIsNotATab(id("D"))),
            ("unknown", fix("zz"), Error::PaneNotFound(id("zz"))),
            (
                "release unknown",
                unfix("zz"),
                Error::PaneNotFound(id("zz")),
            ),
        ];
        for (name, command, error) in cases {
            let mut layout = with_fixed_b();
            let before = layout.clone();
            assert_eq!(layout.apply(command), Err(error), "{name}");
            assert_eq!(layout, before, "{name}: unchanged");
        }
    }

    #[test]
    fn a_tab_that_stands_in_no_chat_cannot_be_fixed() {
        let mut layout = fixture();
        let settings = PaneInstance {
            type_id: PaneTypeId::new(PaneTypeId::SETTINGS).unwrap(),
            ..editor("s")
        };
        let open = Command::OpenPane {
            tab: TabId(3),
            instance: settings,
            placement: Some(at("Z", Edge::Right)),
        };
        apply(&mut layout, open);
        assert_eq!(layout.apply(fix("s")), Err(Error::NotAChat(id("s"))));
    }
}
