mod review_ask;
mod review_purpose;
mod review_tool;

pub use review_ask::ReviewAsk;
pub use review_purpose::ReviewPurpose;
pub use review_tool::ReviewTool;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Review {
    pub purpose: ReviewPurpose,
    pub name: String,
    pub version: String,
    pub author: String,
    pub host: Option<String>,
    pub adds: Vec<String>,
    pub asks: Vec<ReviewAsk>,
    pub tools: Vec<ReviewTool>,
    pub commands: Vec<String>,
}
