use crate::error::Result;
use crate::dialog::menu::MenuRequest;
use crate::hosted_page::view::ParentWindow;

pub type ChosenEntry = Box<dyn FnOnce(Option<Vec<usize>>) + Send + 'static>;

pub trait MenuPopping {
    fn popup_menu(
        &self,
        parent: ParentWindow,
        request: MenuRequest,
        answer: ChosenEntry,
    ) -> Result<()>;
}
