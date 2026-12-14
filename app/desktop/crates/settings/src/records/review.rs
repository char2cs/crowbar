use crate::records::review_ask::ReviewAsk;
use crate::records::review_tool::ReviewTool;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Review {
    pub name: String,
    pub version: String,
    pub author: String,
    pub host: Option<String>,
    pub adds: Vec<String>,
    pub asks: Vec<ReviewAsk>,
    pub tools: Vec<ReviewTool>,
}
