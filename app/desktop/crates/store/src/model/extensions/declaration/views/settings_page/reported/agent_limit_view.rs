use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub struct AgentLimitView {
    pub agent: String,
    pub extensions: usize,
}
