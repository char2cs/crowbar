const QUERY_SLOT: &str = "%s";
const ENGINE: &str = "browserSearchEngine";
const CUSTOM_URL: &str = "browserCustomSearchUrl";

#[derive(Debug, Clone, PartialEq, Eq)]
#[non_exhaustive]
pub enum SearchEngine {
    DuckDuckGo,
    Google,
    Bing,
    Brave,
    Custom(String),
}

impl SearchEngine {
    #[must_use]
    pub fn stored(read: impl Fn(&str) -> Option<String>) -> Self {
        match read(ENGINE).as_deref() {
            Some("google") => Self::Google,
            Some("bing") => Self::Bing,
            Some("brave") => Self::Brave,
            Some("custom") => Self::Custom(read(CUSTOM_URL).unwrap_or_default()),
            _ => Self::DuckDuckGo,
        }
    }

    #[must_use]
    pub fn template(&self) -> &str {
        match self {
            Self::DuckDuckGo => "https://duckduckgo.com/?q=%s",
            Self::Google => "https://www.google.com/search?q=%s",
            Self::Bing => "https://www.bing.com/search?q=%s",
            Self::Brave => "https://search.brave.com/search?q=%s",
            Self::Custom(template) if is_usable(template.trim()) => template.trim(),
            Self::Custom(_) => Self::DuckDuckGo.template(),
        }
    }
}

fn is_usable(template: &str) -> bool {
    let web = template.starts_with("http://") || template.starts_with("https://");
    web && template.contains(QUERY_SLOT) && !template.contains(char::is_whitespace)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_usable_custom_template_is_kept_and_a_broken_one_falls_back() {
        let cases = [
            (
                "https://kagi.com/search?q=%s",
                "https://kagi.com/search?q=%s",
            ),
            (
                " https://kagi.com/search?q=%s ",
                "https://kagi.com/search?q=%s",
            ),
            ("https://kagi.com/search", "https://duckduckgo.com/?q=%s"),
            ("ftp://x/%s", "https://duckduckgo.com/?q=%s"),
            ("https://a b/%s", "https://duckduckgo.com/?q=%s"),
        ];
        for (custom, expected) in cases {
            assert_eq!(
                SearchEngine::Custom(custom.to_owned()).template(),
                expected,
                "{custom:?}"
            );
        }
    }

    #[test]
    fn the_stored_engine_picks_its_template_and_a_broken_custom_one_falls_back() {
        const KAGI: &str = "https://kagi.com/search?q=%s";
        const DUCK: &str = "https://duckduckgo.com/?q=%s";
        const GOOGLE: &str = "https://www.google.com/search?q=%s";
        const SPACED: &str = " https://kagi.com/search?q=%s ";
        type Case = (Option<&'static str>, Option<&'static str>, &'static str);
        const CASES: [Case; 7] = [
            (None, None, DUCK),
            (Some("duckduckgo"), None, DUCK),
            (Some("google"), None, GOOGLE),
            (Some("custom"), Some(SPACED), KAGI),
            (Some("custom"), Some("https://kagi.com/search"), DUCK),
            (Some("custom"), None, DUCK),
            (Some("unknown"), Some(KAGI), DUCK),
        ];
        for (engine, custom, want) in CASES {
            let stored = [(ENGINE, engine), (CUSTOM_URL, custom)];
            let named = |key: &str| stored.iter().find(|(name, _)| *name == key);
            let read = |key: &str| named(key)?.1.map(str::to_owned);
            let engine = SearchEngine::stored(read);
            assert_eq!(engine.template(), want, "{stored:?}");
        }
    }
}
