mod context_menu;
mod dropdown_menu;
mod select;

use std::rc::Rc;

use gpui::App;

use crate::display::floating::menu::menu_item::MenuItem;

pub use context_menu::ContextMenu;
pub use dropdown_menu::DropdownMenu;
pub use select::{OptionList, Select};

type MenuBuilder = Rc<dyn Fn(&App) -> Rc<[MenuItem]>>;
