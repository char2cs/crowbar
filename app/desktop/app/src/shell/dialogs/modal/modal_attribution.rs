#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct ModalAttribution {
    pub(crate) extension: String,
    pub(crate) host: Option<String>,
}

impl ModalAttribution {
    pub(crate) fn label(&self) -> String {
        match &self.host {
            Some(host) => format!("{} · {host}", self.extension),
            None => self.extension.clone(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn labelled(host: Option<&str>) -> String {
        ModalAttribution {
            extension: "Git".into(),
            host: host.map(str::to_owned),
        }
        .label()
    }

    #[test]
    fn only_a_remote_engine_adds_its_host_to_the_label() {
        assert_eq!(labelled(None), "Git");
        assert_eq!(labelled(Some("devbox")), "Git · devbox");
    }
}
