use protocol::HostId;
use sheet::Frame;
use transport::PairingLink;

#[derive(Debug, Clone)]
pub enum Start {
    First,
    Add { from: Frame },
    Again { host: HostId, from: Frame },
    Link { link: PairingLink },
}

impl Start {
    pub(crate) fn origin(&self) -> Option<Frame> {
        match self {
            Self::Add { from } | Self::Again { from, .. } => Some(*from),
            Self::First | Self::Link { .. } => None,
        }
    }

    pub(crate) fn awaited(&self) -> Option<&HostId> {
        match self {
            Self::Again { host, .. } => Some(host),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const PLUS: Frame = Frame {
        x: 31.0,
        y: 700.0,
        width: 26.0,
        height: 26.0,
    };

    #[test]
    fn only_a_host_that_is_paired_again_is_awaited() {
        let host = HostId::new("host-1").unwrap();
        let again = Start::Again {
            host: host.clone(),
            from: PLUS,
        };
        let cases = [
            (Start::First, None, None),
            (Start::Add { from: PLUS }, Some(PLUS), None),
            (again, Some(PLUS), Some(&host)),
        ];
        for (start, origin, awaited) in cases {
            assert_eq!(start.origin(), origin, "{start:?}");
            assert_eq!(start.awaited(), awaited, "{start:?}");
        }
    }
}
