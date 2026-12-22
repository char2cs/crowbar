mod routing;

use protocol::{Lifecycle, PaneId};

use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::stage::Stage;

pub(crate) fn wanted_stage(
    runtime: &PaneRuntime,
    id: &PaneId,
    focused: Option<&PaneId>,
) -> Stage {
    if runtime.is_mounted() && focused == Some(id) {
        return Stage::Active;
    }
    Stage::Shown
}

pub(crate) fn lifecycle_for(stage: Stage) -> Lifecycle {
    if stage == Stage::Active {
        return Lifecycle::Activate;
    }
    Lifecycle::Deactivate
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_focused_mounted_pane_is_active_and_the_stage_names_its_event() {
        let id = PaneId::new("p1").unwrap();
        let other = PaneId::new("p2").unwrap();
        let mut runtime = PaneRuntime::new(protocol::PaneTypeId::new("core.chat").unwrap());
        assert_eq!(wanted_stage(&runtime, &id, Some(&id)), Stage::Shown);
        runtime.phase = crate::pane_host::lifecycle::phase::pane_phase::PanePhase::Mounted;
        assert_eq!(wanted_stage(&runtime, &id, Some(&id)), Stage::Active);
        assert_eq!(wanted_stage(&runtime, &id, Some(&other)), Stage::Shown);
        assert_eq!(lifecycle_for(Stage::Active), Lifecycle::Activate);
        assert_eq!(lifecycle_for(Stage::Shown), Lifecycle::Deactivate);
    }
}
