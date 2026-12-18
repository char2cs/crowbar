use crate::error::Result;
use crate::view::Color;
use crate::view::Id;
use crate::view::Placement;
use crate::view::Visibility;

pub trait ViewLayout {
    fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()>;

    fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()>;

    fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()>;
}
