use protocol::{PaneTypeId, Params};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Thread {
    pub id: String,
    pub title: String,
    pub route: String,
    pub space: String,
    pub host: String,
    pub page: Option<(PaneTypeId, Params)>,
    pub empty: Option<bool>,
}
