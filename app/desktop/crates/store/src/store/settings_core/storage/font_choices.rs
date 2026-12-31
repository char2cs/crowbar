use settings::Choice;

use crate::store::settings_core::storage::system_fonts::SystemFonts;

pub(crate) fn fonts(system: &SystemFonts) -> Vec<Choice> {
    listed(&system.all)
}

pub(crate) fn monospace(system: &SystemFonts) -> Vec<Choice> {
    listed(&system.monospace)
}

fn listed(names: &[String]) -> Vec<Choice> {
    let choice = |name: &String| Choice::new(name.as_str(), name.as_str());
    names.iter().map(choice).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn offered(choices: &[Choice]) -> Vec<&str> {
        choices.iter().map(Choice::value).collect()
    }

    #[test]
    fn only_the_given_families_are_offered() {
        let system = SystemFonts {
            all: vec!["CalSansUI".into(), "Geist Mono Variable".into()],
            monospace: vec!["Geist Mono Variable".into()],
        };
        assert_eq!(offered(&fonts(&system)), system.all);
        assert_eq!(offered(&monospace(&system)), system.monospace);
    }
}
