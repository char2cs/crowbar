pub type ChatWorkspaces = std::rc::Rc<dyn Fn(&str) -> Option<String>>;
pub type ListedWorkspaces = std::rc::Rc<dyn Fn(&str) -> bool>;
