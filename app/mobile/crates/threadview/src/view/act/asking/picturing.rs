use gpui::Context;
use sheet::Request;
use sidebar::{Command, ProjectId, SpaceIcon};

use crate::ask::asked::PICTURE;
use crate::view::View;

const TYPES: [&str; 3] = ["image/png", "image/jpeg", "image/webp"];
const MOST_BYTES: u64 = 2 * 1024 * 1024;

impl View {
    pub(super) fn pick_picture(
        &mut self,
        space: ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        self.pictured = Some(space);
        let request = Request::PickPicture {
            id: PICTURE.to_owned(),
            types: TYPES.map(str::to_owned).to_vec(),
            max_bytes: MOST_BYTES,
        };
        Self::ask(request, cx);
    }

    pub(super) fn set_picture(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(project) = self.pictured.take() else {
            return;
        };
        let icon = SpaceIcon::Image(path.to_owned());
        self.send(Command::SetSpaceIcon { project, icon }, cx);
        let paths = vec![path.to_owned()];
        Self::ask(Request::DropFiles { paths }, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, PickedFile};
    use sidebar::Intent;

    use super::*;
    use crate::test_support::screen::Screen;

    fn asked(cx: &mut TestAppContext) -> Screen<'_> {
        let mut screen = Screen::at_home(cx);
        let change = Intent::ChangeSpaceIcon(ProjectId::from("home"));
        screen
            .view
            .update(screen.cx, |view, cx| view.perform(change, cx));
        screen.cx.run_until_parked();
        screen.say(PICTURE, None);
        screen
    }

    fn picture() -> Answer {
        let file = PickedFile {
            name: "mark.png".to_owned(),
            path: "/tmp/mark.png".to_owned(),
            mime: "image/png".to_owned(),
            bytes: 20,
        };
        let id = PICTURE.to_owned();
        Answer::Picture { id, file }
    }

    #[gpui::test]
    fn a_picture_the_person_picks_becomes_the_space_s_icon(cx: &mut TestAppContext) {
        let mut screen = asked(cx);
        let Some(Request::PickPicture { types, .. }) = screen.asked() else {
            panic!("no picture is asked for");
        };
        assert_eq!(types, TYPES);
        screen.answer(&picture());
        screen.answer(&picture());
        let sent = Command::SetSpaceIcon {
            project: ProjectId::from("home"),
            icon: SpaceIcon::Image("/tmp/mark.png".to_owned()),
        };
        assert_eq!(*screen.shell.sent.borrow(), [sent]);
        let paths = vec!["/tmp/mark.png".to_owned()];
        assert_eq!(screen.asked(), Some(Request::DropFiles { paths }));
    }

    #[gpui::test]
    fn no_picture_changes_nothing(cx: &mut TestAppContext) {
        let mut screen = asked(cx);
        let id = PICTURE.to_owned();
        screen.answer(&Answer::Closed { id });
        screen.answer(&picture());
        assert_eq!(*screen.shell.sent.borrow(), []);
    }
}
