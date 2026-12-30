use sheet::{Alert, Button, Request, Role};

const PROBLEM: &str = "problem";
const CLOSE: (&str, &str) = ("close", "OK");

#[must_use]
pub fn problem((title, message): (&str, &str)) -> Request {
    let (id, close) = CLOSE;
    let button = Button {
        id: id.to_owned(),
        title: close.to_owned(),
        role: Role::Main,
        enabled: true,
    };
    Request::Alert(Alert {
        id: PROBLEM.to_owned(),
        title: title.to_owned(),
        message: Some(message.to_owned()),
        field: None,
        buttons: vec![button],
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_problem_can_be_read_and_closed() {
        let Request::Alert(alert) = problem(("Sorry", "No room.")) else {
            panic!("an alert");
        };
        assert_eq!(alert.title, "Sorry");
        assert_eq!(alert.message.as_deref(), Some("No room."));
        let buttons: Vec<_> = alert.buttons.iter().map(|button| &*button.title).collect();
        assert_eq!(buttons, ["OK"]);
    }
}
