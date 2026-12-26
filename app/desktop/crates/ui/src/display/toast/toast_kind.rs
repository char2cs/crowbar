#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
#[non_exhaustive]
pub enum ToastKind {
    #[default]
    Info,
    Success,
    Warning,
    Error,
    Loading,
}

impl ToastKind {
    #[cfg(feature = "automation")]
    pub(crate) fn name(self) -> &'static str {
        match self {
            Self::Info => "info",
            Self::Success => "success",
            Self::Warning => "warning",
            Self::Error => "error",
            Self::Loading => "loading",
        }
    }
}

#[cfg(test)]
mod tests {
    #[cfg(feature = "automation")]
    use super::*;

    #[cfg(feature = "automation")]
    #[test]
    fn every_kind_is_named_in_lower_case() {
        let cases = [
            (ToastKind::Info, "info"),
            (ToastKind::Success, "success"),
            (ToastKind::Warning, "warning"),
            (ToastKind::Error, "error"),
            (ToastKind::Loading, "loading"),
        ];
        for (kind, name) in cases {
            assert_eq!(kind.name(), name);
        }
    }
}
