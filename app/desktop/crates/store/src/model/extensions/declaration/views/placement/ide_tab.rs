use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct IdeTab {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub entry: String,
    #[serde(default)]
    pub when: Vec<String>,
}
