use block2::RcBlock;
use objc2::MainThreadMarker;
use objc2::runtime::Bool;
use objc2_foundation::{NSDictionary, NSString, NSURL};
use objc2_ui_kit::UIApplication;

use crate::error::Error;
use crate::macos::apple::on_main_thread;

pub(crate) fn open(link: &str) -> Result<(), Error> {
    let url = NSURL::URLWithString(&NSString::from_str(link));
    let url = url
        .filter(|url| url.scheme().is_some())
        .ok_or_else(|| Error::Refused {
            target: link.to_owned(),
            reason: "iOS can't read this address",
        })?;
    on_main_thread(move || hand_over(&url));
    Ok(())
}

#[expect(unsafe_code, reason = "openURL takes an untyped dictionary of options")]
fn hand_over(url: &NSURL) {
    let Some(main_thread) = MainThreadMarker::new() else {
        return;
    };
    let told = RcBlock::new(note);
    // SAFETY: the dictionary is empty, so nothing in it has a wrong type.
    unsafe {
        UIApplication::sharedApplication(main_thread).openURL_options_completionHandler(
            url,
            &NSDictionary::new(),
            Some(&told),
        );
    }
}

fn note(opened: Bool) {
    if !opened.as_bool() {
        tracing::warn!("iOS opened no app for a link");
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_address_ios_cannot_read_is_refused() {
        assert!(matches!(open(""), Err(Error::Refused { .. })));
    }
}
