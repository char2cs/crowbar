use gpui::{AnyView, App};

use sheet::Face;

use crate::page::standing::Standing;

pub trait Levels: std::fmt::Debug {
    fn stand(
        &self,
        standing: Standing,
        cx: &mut App,
    ) -> AnyView;

    fn leading(
        &self,
        level: u16,
        cx: &App,
    ) -> Face;

    fn press(
        &self,
        id: &str,
        cx: &mut App,
    );
}
