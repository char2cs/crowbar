use daemonapi::Call;
use serde_json::Value;

use crate::error::Result;
use crate::model::live::fleet::host_desk::roster::{CLIENTS_PATH, Roster, holds_nothing};
use crate::model::live::fleet::turn::Turn;
use crate::model::live::held::HostSlot;
use crate::model::live::state::State;

impl Roster {
    pub(super) async fn leave_to_the_host(
        &self,
        host: &str,
        (client, client_id): (&daemonapi::Client, &str),
    ) {
        let mut next = self.next_turn(Turn::First, host).await;
        while let Some(turn) = next {
            next = match self.ask_the_host(host, (client, client_id)).await {
                Ok(()) => None,
                Err(error) => self.next_turn(turn.unheard(&error), host).await,
            };
        }
    }

    async fn next_turn(
        &self,
        turn: Turn,
        host: &str,
    ) -> Option<Turn> {
        let hub = self.fleet.hub();
        turn.following(hub, |state| slot_of(state, host)).await
    }

    async fn ask_the_host(
        &self,
        host: &str,
        (client, client_id): (&daemonapi::Client, &str),
    ) -> Result<()> {
        let is_paired = match client.send(Call::get(CLIENTS_PATH)).await {
            Ok(listed) => lists(&listed, client_id),
            Err(error) if holds_nothing(&error) => false,
            Err(error) => return Err(error.into()),
        };
        if !is_paired {
            self.forget(host).await;
        }
        Ok(())
    }
}

fn slot_of<'a>(
    state: &'a State,
    host: &str,
) -> Option<&'a HostSlot> {
    state.hosts.iter().find(|slot| slot.spec.id == host)
}

fn lists(
    listed: &Value,
    client_id: &str,
) -> bool {
    let clients = listed.as_array().map_or_default(Vec::as_slice);
    let mut own = clients.iter().filter(|client| client["id"] == client_id);
    own.any(|client| client["revokedAt"].is_null())
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn only_a_pairing_that_was_not_revoked_is_listed() {
        let cases = [
            (json!([{"id": "me"}]), true),
            (
                json!([{"id": "me", "revokedAt": "2026-06-01T12:00:00Z"}]),
                false,
            ),
            (json!([{"id": "another"}]), false),
            (json!([]), false),
        ];
        for (listed, wanted) in cases {
            assert_eq!(lists(&listed, "me"), wanted, "{listed}");
        }
    }
}
