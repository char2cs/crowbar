use daemonapi::Client;

use crate::footer::asking::question::Question;

pub(crate) struct Opened {
    pub(crate) pane: String,
    pub(crate) host: String,
    pub(crate) client: Client,
    pub(crate) question: Question,
}
