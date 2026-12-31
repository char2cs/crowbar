use settings::Client;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Opening {
    pub host: Option<String>,
    pub space: Option<String>,
    pub client: Client,
}
