use serde::Serialize;
use serde::de::DeserializeOwned;

pub(crate) fn alike<Other: DeserializeOwned>(
    said: &(impl Serialize + ?Sized)
) -> serde_json::Result<Other> {
    serde_json::from_value(serde_json::to_value(said)?)
}

#[cfg(test)]
mod tests {
    use protocol::WishAnswer;
    use sheet::Answer;

    use super::*;

    #[test]
    fn a_message_is_read_as_its_twin_or_refused() {
        let effort = Answer::PickEffort {
            effort: "high".to_owned(),
        };
        let want = WishAnswer::PickEffort {
            effort: "high".to_owned(),
        };
        assert_eq!(alike::<WishAnswer>(&effort).ok(), Some(want));
        assert!(alike::<WishAnswer>(&Answer::NewThread).is_err());
    }
}
