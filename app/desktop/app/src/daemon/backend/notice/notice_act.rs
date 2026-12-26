use ui::{ToastContent, ToastLifetime};

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum NoticeAct {
    Keep,
    Settle,
    Dismiss,
    Renew(ToastContent, ToastLifetime),
    WarnLater,
}
