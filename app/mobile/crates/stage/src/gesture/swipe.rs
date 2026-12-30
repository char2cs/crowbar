use crate::gesture::list::List;
use crate::gesture::touch::Touch;
use crate::gesture::touch::way::Way;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Swipe {
    pub(crate) touch: Touch,
    pub(crate) way: Way,
    pub(crate) list: List,
}
