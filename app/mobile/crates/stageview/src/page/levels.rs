use gpui::{AnyView, App};

use crate::page::standing::Standing;

pub trait Levels: std::fmt::Debug {
    fn stand(
        &self,
        standing: Standing,
        cx: &mut App,
    ) -> AnyView;
}
