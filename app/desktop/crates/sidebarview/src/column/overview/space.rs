mod opening;
mod picking;
mod space_head;
mod tail;

pub(crate) use opening::Opener;
pub(super) use opening::{borrowed::Borrowed, heading::Heading};
pub(super) use picking::SpaceRef;
pub(super) use tail::{Tail, TailLine};
