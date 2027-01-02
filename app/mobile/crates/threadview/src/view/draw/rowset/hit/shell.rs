use gpui::{
    App, ClickEvent, Div, InteractiveElement, SharedString, Stateful, StatefulInteractiveElement,
    Styled, Window, div, px,
};
use sidebar::{HostId, ProjectId, RowId};

use crate::view::draw::rowset::hit::{EDGE, Hit, ROW, SIDE, STEP};
use crate::view::draw::rowset::tell;

const CORNER: f32 = 15.0;

impl Hit {
    pub(super) fn opens(
        &self,
        target: (HostId, ProjectId, Option<RowId>),
    ) -> impl Fn(&ClickEvent, &mut Window, &mut App) + 'static {
        let view = self.view.clone();
        move |_, _, cx| {
            let (host, space, row) = &target;
            let place = ((host, space), row.as_ref());
            tell(&view, cx, |view, cx| view.open_found(place, cx));
        }
    }

    pub(super) fn shell(
        &self,
        id: &str,
        indent: u8,
    ) -> Stateful<Div> {
        let look = &self.look;
        let pressed = look.pressed();
        div()
            .id(SharedString::from(id.to_owned()))
            .relative()
            .flex()
            .items_center()
            .h(look.points(ROW))
            .mr(look.points(EDGE))
            .ml(look.points(STEP.mul_add(f32::from(indent), EDGE)))
            .px(px(SIDE))
            .gap(px(SIDE))
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{Command, HostId};

    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_space_of_another_computer_says_so_and_is_opened_there(cx: &mut TestAppContext) {
        let spaces = [("here", "home"), ("box", "work")];
        let spaces = spaces.map(|(host, name)| (project(host, name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        screen.pull_search();
        assert_eq!(screen.element("found home").value, None);
        assert_eq!(screen.element("found work").value.as_deref(), Some("box"));
        screen.press("found work");
        let sent = screen.shell.sent.borrow().first().cloned();
        assert_eq!(sent, Some(Command::SelectHost(HostId::from("box"))));
        assert_eq!(*screen.shell.shown.borrow(), HostId::from("box"));
    }
}
