use slotview::Confirm;
use ui::{AlertButton, AlertRequest, AlertRole};

const CANCEL: &str = "Cancel";
const FALLBACK_LABEL: &str = "Confirm";

fn role(confirm: &Confirm) -> AlertRole {
    if confirm.destructive {
        return AlertRole::Destructive;
    }
    AlertRole::Accept
}

pub(crate) fn confirm_request(confirm: &Confirm) -> AlertRequest {
    let label = Some(confirm.confirm_label.as_str())
        .filter(|label| !label.is_empty())
        .unwrap_or(FALLBACK_LABEL);
    AlertRequest::confirm(
        confirm.title.clone(),
        confirm.body.clone(),
        CANCEL,
        AlertButton::new(label.to_owned(), role(confirm)),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    fn detach() -> Confirm {
        Confirm {
            title: "Detach to manage {branch}".to_owned(),
            body: "{checkout} moves to a detached HEAD.".to_owned(),
            confirm_label: "Detach".to_owned(),
            destructive: false,
        }
    }

    #[test]
    fn the_request_cancels_first_and_paints_destructive_red() {
        let unlabelled = Confirm {
            confirm_label: String::new(),
            ..detach()
        };
        let destructive = Confirm {
            destructive: true,
            ..detach()
        };
        let cases = [
            ("plain", detach(), AlertRole::Accept, "Detach"),
            ("destructive", destructive, AlertRole::Destructive, "Detach"),
            ("no label", unlabelled, AlertRole::Accept, FALLBACK_LABEL),
        ];
        for (name, confirm, role, label) in cases {
            let request = confirm_request(&confirm);
            let go = request
                .buttons
                .get(AlertRequest::GO)
                .map(|button| (button.label.as_ref(), button.role));
            let first = request.buttons.first().map(|button| button.role);
            assert_eq!(go, Some((label, role)), "{name}");
            assert_eq!(first, Some(AlertRole::Cancel), "{name}");
        }
    }
}
