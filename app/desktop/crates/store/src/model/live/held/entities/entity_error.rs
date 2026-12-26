#[derive(Debug, thiserror::Error)]
pub(crate) enum EntityError {
    #[error("unknown entity kind {kind}")]
    UnknownKind { scope: String, kind: String },
    #[error("the entity did not decode: {source}")]
    Unreadable {
        scope: String,
        kind: String,
        source: serde_json::Error,
    },
}

impl EntityError {
    pub(crate) fn scope(&self) -> &str {
        match self {
            Self::UnknownKind { scope, .. } | Self::Unreadable { scope, .. } => scope,
        }
    }

    pub(crate) fn kind(&self) -> &str {
        match self {
            Self::UnknownKind { kind, .. } | Self::Unreadable { kind, .. } => kind,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_error_names_the_scope_and_kind_it_came_from() {
        let error = EntityError::UnknownKind {
            scope: "spaces".into(),
            kind: "project".into(),
        };
        assert_eq!((error.scope(), error.kind()), ("spaces", "project"));
        assert_eq!(error.to_string(), "unknown entity kind project");
    }
}
