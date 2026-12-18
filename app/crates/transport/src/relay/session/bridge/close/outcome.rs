use crate::relay::session::bridge::close::ending::Ending;

#[derive(Debug)]
pub(crate) enum Outcome {
    Upload(Ending),
    Download(Ending),
    Revoked,
}
