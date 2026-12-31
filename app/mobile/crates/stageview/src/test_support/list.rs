use std::rc::Rc;

use gpui::{
    AnyView, App, AppContext as _, Context, Entity, InteractiveElement as _, IntoElement, Render,
    Styled as _, Window, div,
};
use sheet::Face;
use ui::IconName;

use crate::page::body::Body;
use crate::page::filling::Filling;
use crate::page::levels::Levels;
use crate::page::standing::Standing;

#[derive(Debug, Default)]
pub(crate) struct Drawing {
    told: Option<Standing>,
    drawn: Option<Standing>,
    pressed: Vec<String>,
}

#[derive(Debug, Clone)]
pub(crate) struct List(Entity<Drawing>);

impl List {
    pub(crate) fn new(cx: &mut App) -> Self {
        Self(cx.new(|_| Drawing::default()))
    }

    pub(crate) fn filling(&self) -> Filling {
        Filling {
            header: None,
            body: Body::Levels(Rc::new(self.clone())),
            ..Filling::default()
        }
    }

    pub(crate) fn drawn(
        &self,
        cx: &App,
    ) -> Standing {
        self.0.read(cx).drawn.clone().expect("a drawn list")
    }

    pub(crate) fn pressed(
        &self,
        cx: &App,
    ) -> Vec<String> {
        self.0.read(cx).pressed.clone()
    }
}

impl Levels for List {
    fn stand(
        &self,
        standing: Standing,
        cx: &mut App,
    ) -> AnyView {
        self.0.update(cx, |list, cx| {
            list.told = Some(standing);
            cx.notify();
        });
        self.0.clone().into()
    }

    fn leading(
        &self,
        level: u16,
        _: &App,
    ) -> Face {
        let id = format!("way-{level}");
        Face::new((&id, &id), IconName::SidebarToggle)
    }

    fn press(
        &self,
        id: &str,
        cx: &mut App,
    ) {
        self.0
            .update(cx, |list, _| list.pressed.push(id.to_owned()));
    }
}

impl Render for Drawing {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.drawn.clone_from(&self.told);
        div().debug_selector(|| "list".into()).size_full()
    }
}
