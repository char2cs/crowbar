mod review_add;
mod review_ask;
mod review_item;
mod review_purpose;
mod review_section;
mod review_tool;
mod wording;

pub use review_add::ReviewAdd;
pub use review_ask::ReviewAsk;
pub use review_item::ReviewItem;
pub use review_purpose::ReviewPurpose;
pub use review_section::ReviewSection;
pub use review_tool::ReviewTool;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Review {
    pub purpose: ReviewPurpose,
    pub name: String,
    pub description: String,
    pub version: String,
    pub author: String,
    pub host: Option<String>,
    pub adds: Vec<ReviewAdd>,
    pub asks: Vec<ReviewAsk>,
    pub tools: Vec<ReviewTool>,
    pub commands: Vec<String>,
    pub reviewed: String,
    pub refused_answer: Option<String>,
}
