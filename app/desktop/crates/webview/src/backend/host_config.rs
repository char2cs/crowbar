use std::path::PathBuf;
use std::sync::Arc;

use crate::hosted_page::scheme::ProtocolHandler;

#[derive(Clone)]
pub struct HostConfig {
    pub scheme: String,
    pub protocol: Arc<dyn ProtocolHandler>,
    pub data_dir: Option<PathBuf>,
}

impl std::fmt::Debug for HostConfig {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("HostConfig")
            .field("scheme", &self.scheme)
            .field("data_dir", &self.data_dir)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::hosted_page::scheme::ProtocolRequest;
    use crate::hosted_page::scheme::ProtocolResponder;

    struct Silent;

    impl ProtocolHandler for Silent {
        fn handle(
            &self,
            _request: ProtocolRequest,
            _respond: ProtocolResponder,
        ) {
        }
    }

    #[test]
    fn debug_shows_the_scheme_and_hides_the_handler() {
        let config = HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(Silent),
            data_dir: None,
        };
        let text = format!("{config:?}");
        assert!(text.contains("crowbar"), "scheme shown: {text}");
        assert!(!text.contains("Silent"), "handler hidden: {text}");
    }
}
