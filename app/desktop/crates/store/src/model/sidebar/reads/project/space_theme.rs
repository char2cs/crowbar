use sidebar::ProjectId;

use crate::model::live::State;
use crate::model::sidebar::reads::host_of;

pub(crate) fn space_theme(
    state: &State,
    project: &ProjectId,
) -> Option<String> {
    let slot = host_of(state, project.as_str())?;
    let view = state.intents.view(slot);
    let theme = &view.spaces.get(project.as_str())?.theme;
    (!theme.is_empty()).then(|| theme.clone())
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_space_has_the_theme_its_computer_sent_and_a_plain_one_is_a_theme() {
        const CASES: [(&str, Option<&str>); 2] =
            [(r#""name":"A""#, None), (r#""theme":"{}""#, Some("{}"))];
        for (field, theme) in CASES {
            let (mut state, _) = state();
            let frame = format!(
                r#"{{"t":"entity","scope":"spaces","kind":"space","id":"p","v":9,"data":{{"id":"p",{field}}}}}"#
            );
            state.apply("local", Frame::decode(&frame).unwrap());
            let p = ProjectId::from("p");
            assert_eq!(space_theme(&state, &p).as_deref(), theme, "{field}");
        }
        let (state, _) = state();
        assert_eq!(space_theme(&state, &ProjectId::from("gone")), None);
    }
}
