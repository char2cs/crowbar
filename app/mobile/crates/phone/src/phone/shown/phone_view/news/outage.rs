use gpui::Task;
use sheet::Link;
use sidebar::{Host, HostId};

#[derive(Debug)]
pub(crate) struct Outage {
    host: HostId,
    name: String,
    link: Option<Link>,
    _until: Option<Task<()>>,
}

impl Outage {
    pub(crate) fn patient(
        host: Host,
        until: Task<()>,
    ) -> Self {
        Self::of(host, (None, Some(until)))
    }

    pub(crate) fn over(
        host: Host,
        until: Task<()>,
    ) -> Self {
        Self::of(host, (Some(Link::Connected), Some(until)))
    }

    fn of(
        host: Host,
        (link, until): (Option<Link>, Option<Task<()>>),
    ) -> Self {
        Self {
            host: host.id,
            name: host.name,
            link,
            _until: until,
        }
    }

    pub(crate) fn told(self) -> Self {
        Self {
            link: Some(Link::Reconnecting),
            _until: None,
            ..self
        }
    }

    pub(crate) fn goes_on(
        self,
        host: Host,
    ) -> Option<Self> {
        if self.is_over() && !self.is_of(&host) {
            return None;
        }
        if self.is_over() {
            return Some(self.told());
        }
        Some(Self {
            host: host.id,
            name: host.name,
            ..self
        })
    }

    pub(crate) fn is_of(
        &self,
        host: &Host,
    ) -> bool {
        self.host == host.id
    }

    pub(crate) fn is_over(&self) -> bool {
        self.link == Some(Link::Connected)
    }

    pub(crate) fn name(&self) -> &str {
        &self.name
    }

    pub(crate) fn link(&self) -> Option<Link> {
        self.link
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{HostKind, HostState};

    use super::*;

    fn host(id: &str) -> Host {
        Host {
            id: id.into(),
            name: id.to_owned(),
            state: HostState::Down,
            kind: HostKind::Remote,
            endpoint: None,
        }
    }

    type Told = Option<(String, Option<Link>)>;

    fn after(
        was: Outage,
        next: &str,
    ) -> Told {
        let next = was.goes_on(host(next));
        next.map(|outage| (outage.name().to_owned(), outage.link()))
    }

    #[test]
    fn a_loss_that_goes_on_keeps_what_was_said_and_takes_the_name() {
        let named = |name: &str, link| Some((name.to_owned(), link));
        let back = Some(Link::Reconnecting);
        let patient = || Outage::patient(host("studio"), Task::ready(()));
        let over = || Outage::over(host("studio"), Task::ready(()));
        assert_eq!(after(patient(), "attic"), named("attic", None));
        assert_eq!(after(patient().told(), "studio"), named("studio", back));
        assert_eq!(after(patient().told(), "attic"), named("attic", back));
        assert_eq!(after(over(), "studio"), named("studio", back));
        assert_eq!(after(over(), "attic"), None, "another loss begins");
    }
}
