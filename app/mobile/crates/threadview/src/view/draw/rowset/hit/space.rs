use gpui::{
    AnyElement, Div, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement,
    Styled, div, font, relative,
};
use sidebar::Project;

use crate::look::Look;
use crate::look::face::label::Label;
use crate::look::face::{GLYPH, NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::look::tile::tile;
use crate::page::search::finder::LINE;
use crate::view::draw::rowset::hit::{Hit, ROW, SIDE};

const FROM: (f32, f32) = (13.5, 18.0);
const FROM_SHARE: f32 = 0.5;

impl Hit {
    pub(super) fn points_of_a_space(
        &self,
        project: &Project,
        host: Option<&str>,
    ) -> f32 {
        let (look, room) = (&self.look, self.room_beside());
        let from = host.filter(|_| look.is_huge());
        let from = from.map(|host| self.from(host).height(look, room));
        LINE + self.name(project).more(look, room) + from.unwrap_or_default()
    }

    fn room_beside(&self) -> f32 {
        self.seat(0).room - f32::from(self.look.picture(GLYPH)) - SIDE
    }

    fn name<'a>(
        &self,
        project: &'a Project,
    ) -> Label<'a> {
        Label::of(&project.name, font(self.look.heading), (NAME, NAME_LINE))
    }

    fn from<'a>(
        &self,
        host: &'a str,
    ) -> Label<'a> {
        Label::of(host, font(self.look.text), FROM)
    }

    pub(super) fn space(
        &self,
        project: &Project,
        host: Option<&str>,
        points: f32,
    ) -> AnyElement {
        let (look, room) = (&self.look, self.room_beside());
        let name = self.name(project).drawn(look, room);
        let from = host.map(|host| {
            let from = self.from(host).drawn(look, room);
            let from = from.debug_selector(|| "found-from".into());
            from.min_w_0().text_color(look.quiet())
        });
        let thing = Thing::FoundSpace(project.id.clone());
        let target = (project.host.clone(), project.id.clone(), None);
        let shell = self
            .shell(&thing.id(), 0)
            .on_click(self.opens(target))
            .h(look.points(points - (LINE - ROW)))
            .child(tile(&project.mark, look.picture(GLYPH), look))
            .children(beside_or_below((name, from), look));
        let sight = Sight::button(project.name.clone(), thing).valued(host.map(str::to_owned));
        self.sights.note(shell, sight).into_any_element()
    }
}

fn beside_or_below(
    (name, from): (Div, Option<Div>),
    look: &Look,
) -> Vec<Div> {
    if look.is_huge() {
        let words = div().flex_1().min_w_0();
        return vec![words.child(name).children(from)];
    }
    let from = from.map(|from| from.max_w(relative(FROM_SHARE)));
    let name = name.flex_1().min_w_0();
    [Some(name), from].into_iter().flatten().collect()
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn the_name_of_a_computer_stays_within_its_line(cx: &mut TestAppContext) {
        let spaces = [
            ("here", "home"),
            (
                "the computer in the upstairs study behind the kitchen",
                "work",
            ),
        ];
        let spaces = spaces.map(|(host, name)| (project(host, name), Vec::new()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        screen.pull_search();
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 3.0)));
        screen.refresh();
        let line = screen.element("found work").frame;
        let from = screen.cx.debug_bounds("found-from").expect("the computer");
        assert!(from.right() <= line.right(), "{from:?} {line:?}");
    }
}
