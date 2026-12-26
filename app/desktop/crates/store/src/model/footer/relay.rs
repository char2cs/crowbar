use protocol::{
    Choice, CommandId, Contribution, DisplayText, ExtensionId, Field, FieldKind, Footer,
    FooterState, OptionsSource, SlotItems, Unanswered,
};

use crate::footer::contribution::contributor::Contributor;
use crate::footer::contribution::contributor_state::ContributorState;
use crate::footer::views::choice_view::ChoiceView;
use crate::footer::views::field_view::FieldView;
use crate::footer::views::footer_view::FooterView;

const TEXT: &str = "text";
const TOGGLE: &str = "toggle";
const SELECT: &str = "select";
const MULTISELECT: &str = "multiselect";

pub fn relay(
    list: &[Contributor],
    name_of: impl Fn(&str) -> Option<String>,
) -> (SlotItems<Footer>, FooterState) {
    let mut items = Vec::new();
    let mut state = FooterState::default();
    for contributor in list {
        place(contributor, &name_of, (&mut items, &mut state));
    }
    (SlotItems(items), state)
}

fn place(
    contributor: &Contributor,
    name_of: &impl Fn(&str) -> Option<String>,
    (items, state): (&mut Vec<Contribution<Footer>>, &mut FooterState),
) {
    let Ok(extension_id) = ExtensionId::new(&contributor.extension) else {
        return;
    };
    match &contributor.state {
        ContributorState::Waiting => state.waiting.push(extension_id),
        ContributorState::DidNotAnswer => {
            let silent = unanswered(extension_id, &contributor.extension, name_of);
            state.did_not_answer.extend(silent);
        },
        ContributorState::Ready(view) => items.extend(contribution_of(extension_id, view)),
    }
}

fn unanswered(
    extension_id: ExtensionId,
    extension: &str,
    name_of: &impl Fn(&str) -> Option<String>,
) -> Option<Unanswered> {
    let name = name_of(extension).unwrap_or_else(|| extension.to_owned());
    Some(Unanswered {
        extension_id,
        name: DisplayText::new(name).ok()?,
    })
}

fn contribution_of(
    extension_id: ExtensionId,
    view: &FooterView,
) -> Option<Contribution<Footer>> {
    let submit = CommandId::new(&view.submit).ok()?;
    let fields = view.fields.iter().filter_map(field_of).collect();
    Some(Contribution {
        extension_id,
        item: Footer { fields, submit },
    })
}

fn text(value: &str) -> Option<DisplayText> {
    DisplayText::new(value).ok()
}

fn optional_text(value: Option<&String>) -> protocol::Result<Option<DisplayText>> {
    value.map(DisplayText::new).transpose()
}

fn field_of(view: &FieldView) -> Option<Field> {
    let show_if = match &view.show_if {
        Some(rule) => Some((text(&rule.field)?, text(&rule.value)?)),
        None => None,
    };
    Some(Field {
        id: text(&view.id)?,
        label: text(&view.label)?,
        kind: kind_of(view)?,
        required: view.required,
        default: optional_text(view.default.as_ref()).ok()?,
        placeholder: optional_text(view.placeholder.as_ref()).ok()?,
        pattern: optional_text(view.pattern.as_ref()).ok()?,
        show_if,
    })
}

fn kind_of(view: &FieldView) -> Option<FieldKind> {
    match view.kind.as_str() {
        TEXT => Some(FieldKind::Text),
        TOGGLE => Some(FieldKind::Toggle(view.toggle.unwrap_or(false))),
        SELECT => options_of(view).map(FieldKind::Select),
        MULTISELECT => options_of(view).map(FieldKind::Multiselect),
        _ => None,
    }
}

fn options_of(view: &FieldView) -> Option<OptionsSource> {
    if let Some(action) = &view.options_action {
        return CommandId::new(action).ok().map(OptionsSource::FromAction);
    }
    let choices = view.options.iter().map(choice_of).collect::<Option<_>>()?;
    Some(OptionsSource::Fixed(choices))
}

fn choice_of(view: &ChoiceView) -> Option<Choice> {
    Some(Choice {
        value: text(&view.value)?,
        label: text(&view.label)?,
        icon: optional_text(view.icon.as_ref()).ok()?,
        enabled: view.enabled,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn ready(
        extension: &str,
        footer: &str,
    ) -> Contributor {
        Contributor {
            extension: extension.to_owned(),
            state: ContributorState::Ready(serde_json::from_str(footer).unwrap()),
        }
    }

    fn state(
        extension: &str,
        state: ContributorState,
    ) -> Contributor {
        Contributor {
            extension: extension.to_owned(),
            state,
        }
    }

    fn names(id: &str) -> Option<String> {
        (id == "jira").then(|| "Jira".to_owned())
    }

    const FULL: &str = r#"{"fields":[{"id":"where","label":"Where","kind":"select","required":true,"default":"here","showIf":{"field":"mode","value":"new"},"options":[{"value":"here","label":"This worktree","enabled":true}]},{"id":"from","label":"From","kind":"multiselect","required":false,"optionsAction":"git.remote-branches"},{"id":"push","label":"Push","kind":"toggle","required":false,"toggle":true},{"id":"name","label":"Name","kind":"text","required":false,"placeholder":"feat/x","pattern":"^[a-z/]+$"}],"submit":"git.create"}"#;
    const FULL_OUT: &str = r#"[{"extensionId":"git","fields":[{"id":"where","label":"Where","kind":{"kind":"select","value":{"kind":"fixed","value":[{"value":"here","label":"This worktree","enabled":true}]}},"required":true,"default":"here","showIf":["mode","new"]},{"id":"from","label":"From","kind":{"kind":"multiselect","value":{"kind":"fromAction","value":"git.remote-branches"}},"required":false},{"id":"push","label":"Push","kind":{"kind":"toggle","value":true},"required":false},{"id":"name","label":"Name","kind":{"kind":"text"},"required":false,"placeholder":"feat/x","pattern":"^[a-z/]+$"}],"submit":"git.create"}]"#;

    #[test]
    fn a_ready_footer_maps_each_field_kind_and_options_source() {
        let cases = [(FULL, FULL_OUT)];
        for (footer, expected) in cases {
            let (items, _) = relay(&[ready("git", footer)], names);
            assert_eq!(serde_json::to_string(&items).unwrap(), expected);
        }
    }

    #[test]
    fn waiting_and_silent_contributors_become_the_state_with_names() {
        let list = [
            state("git", ContributorState::Waiting),
            state("jira", ContributorState::DidNotAnswer),
            state("wf", ContributorState::DidNotAnswer),
        ];
        let (items, state) = relay(&list, names);
        assert_eq!(items.0, []);
        assert_eq!(
            serde_json::to_string(&state).unwrap(),
            r#"{"waiting":["git"],"didNotAnswer":[{"extensionId":"jira","name":"Jira"},{"extensionId":"wf","name":"wf"}]}"#
        );
    }

    #[test]
    fn an_unknown_kind_or_invalid_text_drops_only_that_field() {
        let long = "x".repeat(2000);
        let footer = format!(
            r#"{{"fields":[{{"id":"a","label":"A","kind":"sparkly","required":false}},{{"id":"b","label":"{long}","kind":"text","required":false}},{{"id":"c","label":"C","kind":"text","required":false}}],"submit":"x.go"}}"#
        );
        let (items, _) = relay(&[ready("git", &footer)], names);
        let ids: Vec<&str> = items.0[0]
            .item
            .fields
            .iter()
            .map(|f| f.id.as_str())
            .collect();
        assert_eq!(ids, ["c"]);
    }

    #[test]
    fn an_invalid_submit_or_extension_drops_the_contributor() {
        let bad_submit = ready("git", r#"{"fields":[],"submit":"a b"}"#);
        let bad_id = ready("Git!", r#"{"fields":[],"submit":"x.go"}"#);
        let (items, state) = relay(&[bad_submit, bad_id], names);
        assert_eq!(items.0, []);
        assert_eq!(state, FooterState::default());
    }
}
