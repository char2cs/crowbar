use std::future::Future;

use tokio::task::{JoinError, JoinSet};

use crate::error::Error;
use crate::transport::remote::dial::slower::Slower;

pub(crate) async fn first_right<T, F>(
    calls: impl IntoIterator<Item = F>
) -> Result<(T, Slower<T>), Error>
where
    T: Send + 'static,
    F: Future<Output = Result<T, Error>> + Send + 'static,
{
    let mut running: JoinSet<Result<T, Error>> = calls.into_iter().collect();
    let mut failure = None;
    while let Some(joined) = running.join_next().await {
        match settled(joined) {
            Ok(right) => return Ok((right, Slower::new(running))),
            Err(error) => failure = Some(graver(failure, error)),
        }
    }
    Err(failure.unwrap_or_else(|| Error::HostUnreachable("the host has no address".to_owned())))
}

fn settled<T>(joined: Result<Result<T, Error>, JoinError>) -> Result<T, Error> {
    joined.unwrap_or_else(|error| Err(Error::BlockingTask(error.to_string())))
}

fn graver(
    known: Option<Error>,
    next: Error,
) -> Error {
    known
        .filter(|known| weight(known) > weight(&next))
        .unwrap_or(next)
}

fn weight(error: &Error) -> u8 {
    match error {
        Error::IdentityChanged(_) => 2,
        Error::LocalNetworkClosed { .. } => 1,
        _ => 0,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[derive(Clone, Copy)]
    enum Address {
        Right(u8),
        AnotherComputer,
        Closed,
        Dead,
        Silent,
    }

    async fn call(address: Address) -> Result<u8, Error> {
        match address {
            Address::Right(which) => Ok(which),
            Address::AnotherComputer => Err(Error::IdentityChanged("another".into())),
            Address::Closed => Err(Error::LocalNetworkClosed {
                endpoint: "near".into(),
                source: std::io::ErrorKind::HostUnreachable.into(),
            }),
            Address::Dead => Err(Error::HostUnreachable("dead".into())),
            Address::Silent => std::future::pending().await,
        }
    }

    type Case = (&'static str, &'static [Address], &'static str);

    const CASES: [Case; 9] = [
        ("one right address", &[Address::Right(1)], "1"),
        (
            "a silent address is not waited for",
            &[Address::Silent, Address::Right(2)],
            "2",
        ),
        (
            "a dead address costs nothing",
            &[Address::Dead, Address::Right(2)],
            "2",
        ),
        (
            "another computer never counts while the right one answers",
            &[Address::AnotherComputer, Address::Right(2), Address::Silent],
            "2",
        ),
        (
            "another computer is told when no address is right",
            &[Address::AnotherComputer, Address::Dead],
            "another",
        ),
        (
            "a closed local network is told before a dead address",
            &[Address::Closed, Address::Dead],
            "cannot reach near: host unreachable",
        ),
        (
            "another computer is told before a closed local network",
            &[Address::AnotherComputer, Address::Closed],
            "another",
        ),
        ("nobody answers", &[Address::Dead, Address::Dead], "dead"),
        ("no address", &[], "the host has no address"),
    ];

    async fn every_case() {
        for (what, addresses, wanted) in CASES {
            let outcome = first_right(addresses.iter().copied().map(call)).await;
            let seen = outcome.map_or_else(|e| e.to_string(), |(which, _)| which.to_string());
            assert_eq!(seen, wanted, "{what}");
        }
    }

    #[tokio::test]
    async fn the_first_right_answer_is_taken_and_the_others_are_dropped() {
        every_case().await;
    }
}
