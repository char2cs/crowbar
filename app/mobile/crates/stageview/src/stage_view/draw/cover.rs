use gpui::{AnyView, App, Window};
use sheet::GlassButton;

pub trait Cover {
    fn view(&self) -> AnyView;

    fn lets_through(
        &self,
        cx: &App,
    ) -> bool;

    fn buttons(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton>;

    fn leave(
        &self,
        cx: &mut App,
    );
}
