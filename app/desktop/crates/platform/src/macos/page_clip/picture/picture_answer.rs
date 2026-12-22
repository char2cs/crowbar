use crate::macos::page_clip::picture::page_pixels::PagePixels;

pub type PictureTaken = Box<dyn FnOnce(Option<PagePixels>) + Send>;

pub(crate) struct PictureAnswer(Option<PictureTaken>);

impl PictureAnswer {
    pub(crate) fn new(done: PictureTaken) -> Self {
        Self(Some(done))
    }

    pub(crate) fn give(
        mut self,
        pixels: Option<PagePixels>,
    ) {
        if let Some(done) = self.0.take() {
            done(pixels);
        }
    }
}

impl Drop for PictureAnswer {
    fn drop(&mut self) {
        if let Some(done) = self.0.take() {
            done(None);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    fn heard() -> (PictureAnswer, mpsc::Receiver<bool>) {
        let (sink, heard) = mpsc::channel();
        let done = Box::new(move |pixels: Option<PagePixels>| {
            sink.send(pixels.is_some()).unwrap_or_default();
        });
        (PictureAnswer::new(done), heard)
    }

    #[test]
    fn the_asker_hears_once_and_hears_nothing_drawn_when_the_answer_is_lost() {
        let (given, told) = heard();
        let pixels = PagePixels {
            width: 1,
            height: 1,
            premultiplied_bgra: vec![0; 4],
        };
        given.give(Some(pixels));
        let (lost, dropped) = heard();
        drop(lost);
        assert_eq!(told.try_iter().collect::<Vec<_>>(), [true], "given");
        assert_eq!(dropped.try_iter().collect::<Vec<_>>(), [false], "lost");
    }
}
