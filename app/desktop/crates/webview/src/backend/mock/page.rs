use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_capture::{Captured, Revealed, ViewCapture};
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::error::{Error, Result};
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Snapshot;
use crate::hosted_page::view::{Bounds, Corners};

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

    fn readdress(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Readdress {
            id,
            url: url.to_owned(),
        });
        Ok(())
    }

    fn zoom(
        &self,
        id: Id,
        factor: f64,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Zoom { id, factor });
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
    fn capture(
        &self,
        id: Id,
        done: Captured,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Capture { id });
        self.captures.borrow_mut().insert(id, done);
        Ok(())
    }

    fn reveal(
        &self,
        id: Id,
        done: Revealed,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Reveal { id });
        self.reveals.borrow_mut().insert(id, done);
        Ok(())
    }
}

impl MockPlatform {
    pub fn answer_capture(
        &self,
        id: Id,
        snapshot: Option<Snapshot>,
    ) -> Result<()> {
        let done = self.captures.borrow_mut().remove(&id);
        done.ok_or(Error::UnknownWebView(id))?(snapshot);
        Ok(())
    }

    pub fn finish_reveal(
        &self,
        id: Id,
    ) -> Result<()> {
        let done = self.reveals.borrow_mut().remove(&id);
        done.ok_or(Error::UnknownWebView(id))?();
        Ok(())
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
    fn a_capture_and_a_reveal_wait_until_the_test_finishes_them() {
        let mock = MockPlatform::default();
        let id = Id(2);
        mock.live.borrow_mut().insert(id, Arc::new(|_| {}));
        let (sink, heard) = mpsc::channel();
        let shot = sink.clone();
        mock.capture(
            id,
            Box::new(move |found| shot.send(found.is_some()).unwrap_or_default()),
        )
        .unwrap();
        mock.reveal(id, Box::new(move || sink.send(true).unwrap_or_default()))
            .unwrap();
        assert!(heard.try_recv().is_err(), "both wait");
        let pixels = Snapshot::new((1, 1), vec![0; 4]);
        mock.answer_capture(id, pixels).unwrap();
        mock.finish_reveal(id).unwrap();
        assert_eq!(heard.try_iter().collect::<Vec<_>>(), [true, true]);
        assert_eq!(mock.calls(), [Call::Capture { id }, Call::Reveal { id }]);
        assert!(mock.answer_capture(id, None).is_err(), "answered once");
    }
}
