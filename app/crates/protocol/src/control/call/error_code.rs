use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ErrorCode {
    PermissionDenied,
    NeedsApproval,
    NotActivated,
    Unavailable,
    Timeout,
    InvalidParams,
    Rejected,
}
