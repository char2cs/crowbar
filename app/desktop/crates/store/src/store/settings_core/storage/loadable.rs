use settings::{Record, Records};

#[derive(Debug, Clone)]
pub(crate) enum Loadable<T> {
    Loading,
    Failed,
    Ready(T),
}

impl<T> Loadable<T> {
    pub(crate) fn listed<E: std::fmt::Display>(
        answer: Result<T, E>,
        what: &str,
    ) -> Self {
        match answer {
            Ok(all) => Self::Ready(all),
            Err(error) => {
                tracing::warn!(%error, "the {what} could not be listed");
                Self::Failed
            },
        }
    }

    pub(crate) fn ready(&self) -> Option<&T> {
        match self {
            Self::Ready(held) => Some(held),
            Self::Loading | Self::Failed => None,
        }
    }

    pub(crate) fn records(
        &self,
        of: impl FnOnce(&T) -> Vec<Record>,
    ) -> Records {
        match self {
            Self::Loading => Records::Loading,
            Self::Failed => Records::Failed,
            Self::Ready(held) => Records::Ready(of(held)),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_state_reads_as_its_records_state() {
        let ready = Loadable::Ready(2).records(|count| vec![Record::new("a", "a"); *count]);
        assert!(matches!(ready, Records::Ready(rows) if rows.len() == 2));
        assert_eq!(Loadable::Ready(2).ready(), Some(&2));
        assert_eq!(Loadable::<u8>::Failed.ready(), None);
        assert!(matches!(
            Loadable::<u8>::Loading.records(|_| Vec::new()),
            Records::Loading
        ));
        assert!(matches!(
            Loadable::<u8>::Failed.records(|_| Vec::new()),
            Records::Failed
        ));
    }
}
