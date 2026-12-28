use crate::state::records::Record;

#[derive(Debug, Clone, PartialEq)]
pub struct PermissionSheet {
    pub name: String,
    pub note: Option<String>,
    pub permissions: Vec<Record>,
}
