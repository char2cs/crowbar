use super::SearchHit;

#[derive(Debug, Clone)]
pub(super) struct SearchEntry {
    pub(super) text: String,
    pub(super) within: String,
    pub(super) hit: SearchHit,
}
