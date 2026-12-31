use gpui::{AnyView, App};

pub trait Cover {
    fn view(&self) -> AnyView;

    fn lets_through(
        &self,
        cx: &App,
    ) -> bool;
}
