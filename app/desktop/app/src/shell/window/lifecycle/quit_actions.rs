use gpui::App;
use startup::{Actions, Command};

#[derive(Debug, Clone, Copy)]
pub(crate) struct QuitActions(pub(crate) fn(&mut App));

impl Actions for QuitActions {
    fn perform(
        &self,
        command: Command,
        cx: &mut App,
    ) {
        if command == Command::Quit {
            (self.0)(cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[derive(Default)]
    struct Asked(u32);

    impl gpui::Global for Asked {}

    fn count(cx: &mut App) {
        cx.default_global::<Asked>().0 += 1;
    }

    #[gpui::test]
    fn quit_quits_and_nothing_else_does(cx: &mut TestAppContext) {
        let actions = QuitActions(count);
        cx.update(|cx| actions.perform(Command::OpenLog, cx));
        assert_eq!(cx.update(|cx| cx.default_global::<Asked>().0), 0);
        cx.update(|cx| actions.perform(Command::Quit, cx));
        assert_eq!(cx.update(|cx| cx.default_global::<Asked>().0), 1);
    }
}
