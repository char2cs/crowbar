use sidebar::{Command, Host, Intent};
use ui::IconName;

use crate::page::line::Line;
use crate::view::View;
use crate::view::draw::pages::press;
use crate::view::draw::pages::told::TRY_AGAIN;

const PAIR_AGAIN: (&str, IconName) = ("Pair again", IconName::Plus);
const TURN_ON: &str = "Turn the computer on, or check that Crowbar is running there.";
const REMOVED: &str = "This device was removed there. Pair it again to go on.";

impl View {
    pub(super) fn away_from_the_computer(&self) -> Option<[Line; 2]> {
        let host = self.shelf.computer().host()?;
        if self.shelf.computer().is_unpaired() {
            let note = format!("{} no longer knows this device.", host.name);
            return Some([Line::Note(note), pair_again(host)]);
        }
        let note = format!("{} can't be reached.", host.name);
        let is_given_up = self.shelf.computer().is_given_up();
        is_given_up.then(|| [Line::Note(note), call_again(host)])
    }

    pub(super) fn away_with_nothing_read(&self) -> Option<Vec<Line>> {
        let host = self.shelf.computer().host()?;
        if self.shelf.computer().is_unpaired() {
            let told = (host.state.label(), REMOVED);
            return Some(page(host, told, pair_again(host)));
        }
        let is_offline = self.shelf.computer().is_offline();
        is_offline.then(|| page(host, ("Offline", TURN_ON), call_again(host)))
    }
}

fn page(
    host: &Host,
    (state, note): (&str, &str),
    way: Line,
) -> Vec<Line> {
    let title = Line::Title {
        name: host.name.clone(),
        route: state.to_owned(),
    };
    vec![title, Line::Note(note.to_owned()), way]
}

fn call_again(host: &Host) -> Line {
    let again = Command::RetryHost(host.id.clone());
    press("retry-host", TRY_AGAIN, Intent::Send(again))
}

fn pair_again(host: &Host) -> Line {
    let again = Command::OpenHostSettings(host.id.clone());
    press("pair-again", PAIR_AGAIN, Intent::Send(again))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{HostId, HostState};

    use super::*;
    use crate::Event;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_computer_that_does_not_answer_is_named_even_with_nothing_read(cx: &mut TestAppContext) {
        let shell = Shell::new(vec![(project("here", "home"), Vec::new())]);
        shell.spaces.borrow_mut().clear();
        let mut screen = Screen::open(cx, shell);
        let cases = [
            (HostState::Down, "Offline", TURN_ON),
            (HostState::NeedsRepair, "Needs pairing again", REMOVED),
        ];
        for (state, told, note) in cases {
            screen.shell.is(state);
            screen.refresh();
            let title = screen.element("title");
            assert_eq!(title.label, "here");
            assert_eq!(title.value.as_deref(), Some(told));
            assert_eq!(screen.notes(), [note]);
        }
    }

    #[gpui::test]
    fn a_computer_that_took_the_key_away_can_be_paired_again(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.is(HostState::NeedsRepair);
        screen.refresh();
        assert_eq!(screen.notes(), ["here no longer knows this device."]);
        screen.press("press pair-again");
        let host = HostId::from("here");
        assert_eq!(screen.last(), Some(Event::PairAgain { host }));
        assert_eq!(*screen.shell.sent.borrow(), []);
    }
}
