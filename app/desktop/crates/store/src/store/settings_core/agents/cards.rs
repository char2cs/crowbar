use daemonapi::Switch;
use settings::{Card, CardSource, Fact, Line, Tone};

use crate::model::live::{Provider, id_words};
use crate::store::settings_core::agents::descriptor::descriptor_fact;
use crate::store::settings_core::agents::descriptor::descriptor_report::DescriptorReport;
use crate::store::settings_core::storage::loadable::Loadable;
use crate::store::settings_core::{SettingsCore, locked};

const DESCRIPTORS: &str = "Descriptors";
const CHECKING: &str = "Checking descriptors…";
const UNCHECKED: &str = "Crowbar could not check the descriptors — it could not reach the daemon.";

type Reports = Loadable<Vec<DescriptorReport>>;

fn cards(
    providers: &Loadable<Vec<Provider>>,
    reports: &Reports,
) -> Vec<Card> {
    let known = providers.ready().map_or_default(Vec::as_slice);
    let tools = (!known.is_empty()).then(|| {
        let facts = known.iter().map(tool);
        facts.fold(Card::new("Command-line tools"), Card::fact)
    });
    tools
        .into_iter()
        .chain(descriptors(known, reports))
        .collect()
}

fn tool(provider: &Provider) -> Fact {
    let found = match provider.connected {
        Switch::On => Line::plain("Installed"),
        Switch::Off => Line::plain("Not found").toned(Tone::Warning),
    };
    Fact::new(provider.name(), found)
}

fn descriptors(
    known: &[Provider],
    reports: &Reports,
) -> Option<Card> {
    let card = Card::new(DESCRIPTORS);
    match reports {
        Loadable::Loading => Some(card.line(Line::plain(CHECKING))),
        Loadable::Failed => Some(card.line(Line::plain(UNCHECKED).toned(Tone::Warning))),
        Loadable::Ready(all) if all.is_empty() => None,
        Loadable::Ready(all) => {
            let facts = all.iter().map(|report| judged(report, known));
            Some(facts.fold(card, Card::fact))
        },
    }
}

fn judged(
    report: &DescriptorReport,
    known: &[Provider],
) -> Fact {
    let agent = known.iter().find(|provider| provider.id == report.id);
    let name = agent.map_or_else(|| id_words(&report.id), Provider::name);
    descriptor_fact::fact(report, &name)
}

impl SettingsCore {
    pub(crate) fn cards(
        &self,
        source: &CardSource,
    ) -> Vec<Card> {
        match source {
            CardSource::Agents => {
                let reports = locked(&self.descriptors);
                cards(&locked(&self.agents), &reports)
            },
            CardSource::Extension(id) => self.extension_cards(id),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn providers(json: &str) -> Loadable<Vec<Provider>> {
        Loadable::Ready(serde_json::from_str(json).unwrap())
    }

    fn reports(json: &str) -> Reports {
        Loadable::Ready(serde_json::from_str(json).unwrap())
    }

    type Read<'a> = (&'a str, Vec<(&'a str, &'a str)>);

    fn read(cards: &[Card]) -> Vec<Read<'_>> {
        cards
            .iter()
            .map(|card| {
                let facts = card.facts().iter();
                let facts = facts.map(|fact| (fact.label(), fact.value().text()));
                (card.title(), facts.collect())
            })
            .collect()
    }

    const AGENTS: &str =
        r#"[{"id":"a","displayName":"Agent A","connected":true},{"id":"mine","custom":true}]"#;

    #[test]
    fn each_agent_has_its_tool_and_each_descriptor_its_verdict_under_the_agent_s_name() {
        let checked = reports(r#"[{"id":"a"},{"id":"mine","findings":[{"severity":"warning"}]}]"#);
        let cards = cards(&providers(AGENTS), &checked);
        assert_eq!(
            read(&cards),
            [
                (
                    "Command-line tools",
                    vec![("Agent A", "Installed"), ("Mine", "Not found")]
                ),
                (
                    "Descriptors",
                    vec![("Agent A", "OK"), ("Mine", "1 warning")]
                ),
            ]
        );
        assert_eq!(cards[0].facts()[1].value().tone(), Tone::Warning);
    }

    #[test]
    fn a_card_says_that_the_check_runs_or_failed_and_nothing_known_makes_no_card() {
        let unread = Loadable::Loading;
        let checking = cards(&unread, &Loadable::Loading);
        assert_eq!(checking.len(), 1);
        assert_eq!(checking[0].lines(), [Line::plain(CHECKING)]);
        let failed = cards(&Loadable::Failed, &Loadable::Failed);
        assert_eq!(
            failed[0].lines(),
            [Line::plain(UNCHECKED).toned(Tone::Warning)]
        );
        assert_eq!(cards(&providers("[]"), &reports("[]")), []);
    }
}
