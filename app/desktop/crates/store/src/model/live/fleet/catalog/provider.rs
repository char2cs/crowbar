use serde::Deserialize;

use daemonapi::Switch;

use crate::model::live::fleet::catalog::id_words;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct Provider {
    pub(crate) id: String,
    pub(crate) display_name: String,
    pub(crate) icon: String,
    pub(crate) mcp_enabled: Switch,
    pub(crate) connected: Switch,
    pub(crate) enabled: Switch,
    pub(crate) has_terminal: Switch,
    pub(crate) terminal_start_here: Switch,
    pub(crate) custom: Switch,
    pub(crate) mcp_supported: Option<bool>,
}

impl Provider {
    pub(crate) fn name(&self) -> String {
        let named = Some(&self.display_name).filter(|name| !name.is_empty());
        named.map_or_else(|| id_words(&self.id), String::clone)
    }

    pub(crate) fn takes_tools(&self) -> bool {
        self.mcp_supported != Some(false)
    }

    pub(crate) fn offers_terminal(&self) -> bool {
        self.enabled.is_on() && self.has_terminal.is_on()
    }

    pub(crate) fn lands_on_terminal(&self) -> bool {
        self.offers_terminal() && self.terminal_start_here.is_on()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn provider(json: &str) -> Provider {
        serde_json::from_str(json).unwrap()
    }

    #[test]
    fn a_provider_is_named_by_its_display_name_or_in_words_and_is_custom_only_when_told() {
        const NAMED: [(&str, &str, bool); 4] = [
            (r#"{"id":"a","displayName":"Agent A"}"#, "Agent A", false),
            (r#"{"id":"my-agent","custom":true}"#, "My Agent", true),
            (r#"{"id":"build_bot2"}"#, "Build Bot2", false),
            (r#"{"id":"a","custom":false}"#, "A", false),
        ];
        for (json, name, custom) in NAMED {
            let provider = provider(json);
            assert_eq!(
                (provider.name().as_str(), provider.custom.is_on()),
                (name, custom)
            );
        }
    }

    #[test]
    fn a_provider_takes_tools_unless_the_daemon_says_it_cannot() {
        const TAKES: [(&str, bool); 4] = [
            (r"{}", true),
            (r#"{"mcpSupported":null}"#, true),
            (r#"{"mcpSupported":true}"#, true),
            (r#"{"mcpSupported":false}"#, false),
        ];
        for (json, takes) in TAKES {
            assert_eq!(provider(json).takes_tools(), takes, "{json}");
        }
    }

    const CASES: [(&str, bool); 4] = [
        (r#"{"enabled":true,"hasTerminal":true}"#, true),
        (r#"{"enabled":true,"hasTerminal":false}"#, false),
        (r#"{"enabled":false,"hasTerminal":true}"#, false),
        (r"{}", false),
    ];

    #[test]
    fn a_provider_lands_on_a_terminal_only_when_it_may_start_there() {
        const LANDS: [(&str, bool); 3] = [
            (
                r#"{"enabled":true,"hasTerminal":true,"terminalStartHere":true}"#,
                true,
            ),
            (r#"{"enabled":true,"hasTerminal":true}"#, false),
            (r#"{"enabled":true,"terminalStartHere":true}"#, false),
        ];
        for (json, lands) in LANDS {
            assert_eq!(provider(json).lands_on_terminal(), lands, "{json}");
        }
    }

    #[test]
    fn a_provider_offers_a_terminal_only_when_enabled_and_able() {
        for (json, offers) in CASES {
            assert_eq!(provider(json).offers_terminal(), offers, "{json}");
        }
    }
}
