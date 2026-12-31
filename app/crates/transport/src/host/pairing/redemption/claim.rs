use crate::transport::Credential;

pub(crate) struct Claim {
    pub(crate) code: String,
    pub(crate) name: String,
    pub(crate) held: Option<Credential>,
}
