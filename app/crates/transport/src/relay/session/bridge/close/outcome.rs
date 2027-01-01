use crate::relay::session::bridge::close::ending::Ending;

#[derive(Debug, Clone, Copy)]
pub(crate) enum Outcome {
    Upload(Ending),
    Download(Ending),
    Revoked,
}
