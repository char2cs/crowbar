pub(crate) type ChatWorkspaces = std::rc::Rc<dyn Fn(&str) -> Option<String>>;
pub(crate) type ListedWorkspaces = std::rc::Rc<dyn Fn(&str) -> bool>;
