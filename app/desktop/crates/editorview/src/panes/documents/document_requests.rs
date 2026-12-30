use std::sync::Arc;

use crate::panes::documents::document_request::DocumentRequest;

pub type DocumentRequests = Arc<dyn Fn(DocumentRequest) + Send + Sync>;
