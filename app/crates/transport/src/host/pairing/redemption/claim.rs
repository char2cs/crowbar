use crate::transport::Credential;

pub(crate) struct Claim<'a> {
    pub(crate) code: &'a str,
    pub(crate) name: &'a str,
    pub(crate) held: Option<Credential>,
}
