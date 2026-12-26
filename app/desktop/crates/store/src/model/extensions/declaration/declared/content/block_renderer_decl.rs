use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct BlockRendererDecl {
    pub lang: String,
    #[serde(default)]
    pub entry: String,
}
