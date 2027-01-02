use std::rc::Rc;

use settings::{HOST_RECORDS, Record, RecordBackend, RecordCommand, Records};
use sheet::{Alert, Answer, Entry, Group, Request};

use crate::phone::panel::host::errand::Errand;
use crate::phone::panel::host::host_menu::{action_of, errand_of, menu_of};
use crate::phone::panel::host::host_question::{ID, confirming, renaming};
use crate::phone::panel::question::YES;
use crate::phone::swift::voice::Voice;

const MENU: &str = "host-";

pub struct HostPanel {
    records: Rc<dyn RecordBackend>,
    voice: Rc<dyn Voice>,
    asked: Option<(String, Errand)>,
}

impl HostPanel {
    #[must_use]
    pub fn new(
        records: Rc<dyn RecordBackend>,
        voice: Rc<dyn Voice>,
    ) -> Self {
        Self {
            records,
            voice,
            asked: None,
        }
    }

    #[must_use]
    pub fn menu(
        &self,
        host: &str,
    ) -> Option<(String, Group<Entry>)> {
        let record = self.record(host)?;
        Some((format!("{MENU}{host}"), menu_of(&record)?))
    }

    pub fn hear(
        &mut self,
        answer: &Answer,
    ) -> Result<(), settings::Error> {
        match answer {
            Answer::PickEntry { menu, entry } => self.pick(menu, entry),
            Answer::PressButton {
                alert,
                button,
                text,
            } if alert == ID => self.decide(button, text.as_deref()),
            _ => Ok(()),
        }
    }

    fn record(
        &self,
        host: &str,
    ) -> Option<Record> {
        let Records::Ready(hosts) = self.records.records(HOST_RECORDS) else {
            return None;
        };
        hosts.into_iter().find(|record| record.id() == host)
    }

    fn pick(
        &mut self,
        menu: &str,
        entry: &str,
    ) -> Result<(), settings::Error> {
        let Some(host) = menu.strip_prefix(MENU) else {
            return Ok(());
        };
        let Some(record) = self.record(host) else {
            return Ok(());
        };
        let errand = errand_of(entry);
        if let Some(question) = question_of(&record, &errand) {
            self.asked = Some((host.to_owned(), errand));
            self.voice.say(&Request::Alert(question));
            return Ok(());
        }
        self.run((host, errand), None)
    }

    fn decide(
        &mut self,
        button: &str,
        text: Option<&str>,
    ) -> Result<(), settings::Error> {
        let Some((host, errand)) = self.asked.take().filter(|_| button == YES) else {
            return Ok(());
        };
        self.run((&host, errand), text)
    }

    fn run(
        &self,
        (host, errand): (&str, Errand),
        text: Option<&str>,
    ) -> Result<(), settings::Error> {
        let command = match (errand, text) {
            (Errand::Run(action), _) => RecordCommand::Run { action },
            (Errand::Rename, Some(to)) => RecordCommand::Rename { to: to.to_owned() },
            (Errand::Rename, None) => return Ok(()),
        };
        self.records.apply(HOST_RECORDS, host, command)
    }
}

fn question_of(
    record: &Record,
    errand: &Errand,
) -> Option<Alert> {
    match errand {
        Errand::Rename => Some(renaming(record)),
        Errand::Run(id) => action_of(record, id)?.confirmation().map(confirming),
    }
}

impl std::fmt::Debug for HostPanel {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("HostPanel")
            .field("asked", &self.asked)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use settings::{FakeBackend, RecordAction, Snapshot, Values};

    use super::*;
    use crate::phone::shown::test_support::spoken::Spoken;

    #[test]
    fn only_the_host_of_the_menu_is_told_what_to_do() {
        let record = Record::new("box", "Box").action(RecordAction::text("reconnect", "Again"));
        let backend = FakeBackend::new(Snapshot::new(Values::default()))
            .with_records(HOST_RECORDS, Records::Ready(vec![record]));
        let mut panel = HostPanel::new(Rc::new(backend.clone()), Rc::new(Spoken::default()));
        let (id, _) = panel.menu("box").unwrap();
        assert_eq!((id.as_str(), panel.menu("other")), ("host-box", None));
        for (menu, times) in [("box", 0), ("host-other", 0), ("host-box", 1)] {
            let (menu, entry) = (menu.to_owned(), "reconnect".to_owned());
            panel.hear(&Answer::PickEntry { menu, entry }).unwrap();
            assert_eq!(backend.commands().len(), times);
        }
    }
}
