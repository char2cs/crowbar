use serde::Deserialize;

use crate::extensions::declaration::declared::flow::flow_badge_decl::FlowBadgeDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct FlowDecl {
    pub id: String,
    #[serde(default)]
    pub question: String,
    #[serde(default)]
    pub badge: Option<FlowBadgeDecl>,
    #[serde(default)]
    pub submit: bool,
}
