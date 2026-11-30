use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view::page_control::PageControl;
use crate::backend::view::view_capture::ViewCapture;
use crate::backend::view::view_cutout::ViewCutout;
use crate::backend::view::view_probe::ViewProbe;
use crate::error::Result;
use crate::view::Id;
use crate::view::Snapshot;
use crate::view::{Bounds, Corners};

impl PageControl for MockPlatform {
    fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Eval {
            id,
            script: script.to_owned(),
        });
        Ok(())
    }

    fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Navigate {
            id,
            url: url.to_owned(),
        });
        Ok(())
    }
}

impl ViewProbe for MockPlatform {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Ask {
            id,
            script: script.to_owned(),
        });
        self.asked.borrow_mut().insert(id, reply);
        Ok(())
    }
}

impl ViewCapture for MockPlatform {
    fn snapshot(
        &self,
        id: Id,
    ) -> Result<Option<Snapshot>> {
        self.record(Call::Snapshot { id });
        Ok(None)
    }
}

impl ViewCutout for MockPlatform {
    fn set_cutout(
        &self,
        id: Id,
        hole: Option<Bounds>,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::SetCutout { id, hole });
        Ok(())
    }

    fn set_corners(
        &self,
        id: Id,
        corners: Corners,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::SetCorners { id, corners });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, mpsc};

    use super::*;
    use crate::error::Error;

    #[test]
    fn a_question_is_recorded_and_the_test_answers_it_once() {
        let mock = MockPlatform::default();
        let id = Id(4);
        let refused = mock.ask(id, "1", Box::new(|_| {}));
        assert!(
            matches!(refused, Err(Error::UnknownWebView(_))),
            "dead view"
        );
        mock.live.borrow_mut().insert(id, Arc::new(|_| {}));
        let (sink, answers) = mpsc::channel();
        let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
        mock.ask(id, "where", reply).unwrap();
        let asked = Call::Ask {
            id,
            script: "where".into(),
        };
        assert_eq!(mock.calls(), [asked]);
        mock.answer(id, "here").unwrap();
        assert_eq!(answers.try_recv().as_deref(), Ok("here"));
        assert!(mock.answer(id, "again").is_err(), "nothing waits");
    }

    #[test]
    fn scripts_and_navigation_need_a_live_view_and_snapshots_are_recorded() {
        let mock = MockPlatform::default();
        let id = Id(3);
        assert!(
            matches!(mock.eval(id, "1"), Err(Error::UnknownWebView(_))),
            "eval"
        );
        assert!(
            matches!(mock.navigate(id, "x"), Err(Error::UnknownWebView(_))),
            "navigate"
        );
        assert!(matches!(mock.snapshot(id), Ok(None)), "no pixels");
        assert_eq!(
            mock.calls(),
            [Call::Snapshot { id }],
            "only the snapshot was recorded"
        );
    }
}
