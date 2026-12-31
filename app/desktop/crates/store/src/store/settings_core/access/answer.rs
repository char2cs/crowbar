use crate::model::live::{Asked, Outcome};
use crate::store::settings_core::SettingsCore;
use crate::store::settings_core::devices::engine_target::EngineTarget;

impl SettingsCore {
    pub(crate) fn answer(
        &self,
        asked: Option<Asked>,
        told: Outcome,
    ) {
        (self.outcome)(match asked {
            Some(asked) => told.answering(asked),
            None => told,
        });
    }

    pub(crate) fn answer_from(
        &self,
        target: &EngineTarget,
        asked: Asked,
        told: Outcome,
    ) {
        self.answer(self.keep(target, || asked), told);
    }
}

#[cfg(test)]
mod tests {
    use settings::Key;

    use super::*;
    use crate::store::settings_core::locked;
    use crate::test_support::{SettingsRig, box_daemon};

    #[tokio::test]
    async fn an_answer_names_its_command_while_the_host_it_was_for_is_shown() {
        let rig = SettingsRig::with_box(&box_daemon()).await;
        let asked = || Asked::Setting(Key::new("tabSize"));
        let failed = || Outcome::Failed("No answer".to_owned());
        let target = rig.core.engine_target().unwrap();
        rig.core.answer_from(&target, asked(), failed());
        rig.core.choose_engine_host("box").unwrap();
        rig.core.answer_from(&target, asked(), failed());
        assert_eq!(
            *locked(&rig.told),
            [failed().answering(asked()), failed()],
            "the row of another host is not blamed"
        );
    }
}
