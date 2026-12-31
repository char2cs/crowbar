const BUNDLED_UI: [&str; 3] = ["CalSansUI", "Geist Variable", "Instrument Serif"];
const BUNDLED_MONO: &str = "Geist Mono Variable";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SystemFonts {
    pub all: Vec<String>,
    pub monospace: Vec<String>,
}

impl Default for SystemFonts {
    fn default() -> Self {
        Self::beside_ours(&[], &[])
    }
}

impl SystemFonts {
    #[must_use]
    pub fn beside_ours(
        all: &[String],
        monospace: &[String],
    ) -> Self {
        let bundled = BUNDLED_UI.into_iter().chain([BUNDLED_MONO]);
        Self {
            all: listed(bundled.collect(), all),
            monospace: listed(vec![BUNDLED_MONO], monospace),
        }
    }
}

fn listed<'a>(
    mut names: Vec<&'a str>,
    system: &'a [String],
) -> Vec<String> {
    let extra = system.iter().map(String::as_str);
    let extra: Vec<&str> = extra.filter(|name| !names.contains(name)).collect();
    names.extend(extra);
    names.into_iter().map(str::to_owned).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn bundled_fonts_come_first_and_a_system_family_is_listed_once() {
        let all = ["Geist Variable", "DejaVu Sans"].map(str::to_owned);
        let mono = ["DejaVu Sans Mono"].map(str::to_owned);
        let system = SystemFonts::beside_ours(&all, &mono);
        assert_eq!(
            system.all,
            [
                "CalSansUI",
                "Geist Variable",
                "Instrument Serif",
                "Geist Mono Variable",
                "DejaVu Sans"
            ]
        );
        assert_eq!(
            system.monospace,
            ["Geist Mono Variable", "DejaVu Sans Mono"]
        );
    }
}
