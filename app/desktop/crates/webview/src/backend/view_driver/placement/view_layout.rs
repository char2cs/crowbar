use crate::error::Result;
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Placement;
use crate::hosted_page::view::Visibility;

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
