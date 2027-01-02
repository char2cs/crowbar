#![expect(unsafe_code, reason = "an Objective-C page delegate")]

use objc2::rc::Retained;
use objc2::runtime::{AnyObject, Sel};
use objc2::{DefinedClass as _, MainThreadOnly, define_class, msg_send};
use objc2_foundation::{NSError, NSObject, NSObjectProtocol, NSURL, NSURLErrorCancelled};

use crate::ios::ask::on_load::OnLoad;
use crate::ios::ask::page_load::PageLoad;
use crate::ios::page::page_frame::PageFrame;

const BLANK: &str = "about:blank";
const WEBKIT: &str = "WebKitErrorDomain";

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = (Retained<AnyObject>, OnLoad)]
    #[derive(Debug)]
    pub(super) struct LoadWatch;

    impl LoadWatch {
        #[unsafe(method(respondsToSelector:))]
        fn responds_to(&self, selector: Sel) -> bool {
            // SAFETY: NSObject implements `respondsToSelector:` with this signature.
            let own: bool = unsafe { msg_send![super(self), respondsToSelector: selector] };
            own || self.ivars().0.class().responds_to(selector)
        }

        #[unsafe(method(forwardingTargetForSelector:))]
        fn forwarding_target(&self, _selector: Sel) -> *const AnyObject {
            Retained::as_ptr(&self.ivars().0)
        }

        #[unsafe(method(webView:didStartProvisionalNavigation:))]
        fn began(
            &self,
            page: &AnyObject,
            _load: Option<&AnyObject>,
        ) {
            if let Some(url) = address(page) {
                self.ivars().1.tell(PageLoad::Begun(url));
            }
        }

        #[unsafe(method(webView:didFailProvisionalNavigation:withError:))]
        fn was_not_reached(
            &self,
            page: &AnyObject,
            _load: Option<&AnyObject>,
            error: &NSError,
        ) {
            if let Some(end) = end_of(error, shown(page)) {
                self.ivars().1.tell(end);
            }
        }

        #[unsafe(method(webView:didFailNavigation:withError:))]
        fn was_cut_short(
            &self,
            page: &AnyObject,
            _load: Option<&AnyObject>,
            _error: &NSError,
        ) {
            if let Some(url) = address(page) {
                self.ivars().1.tell(PageLoad::Over(url));
            }
        }
    }

    // SAFETY: NSObjectProtocol has no requirements beyond NSObject's.
    unsafe impl NSObjectProtocol for LoadWatch {}
);

fn end_of(
    error: &NSError,
    shown: Option<String>,
) -> Option<PageLoad> {
    if error.code() == NSURLErrorCancelled {
        return None;
    }
    let is_kept = error.domain().to_string() == WEBKIT;
    let kept = shown.filter(|_| is_kept).map(PageLoad::Over);
    Some(kept.unwrap_or_else(|| PageLoad::Failed(error.localizedDescription().to_string())))
}

fn address(holder: &AnyObject) -> Option<String> {
    // SAFETY: a page and an entry of its history answer their address or nil.
    let url: Option<Retained<NSURL>> = unsafe { msg_send![holder, URL] };
    Some(url?.absoluteString()?.to_string())
}

fn shown(page: &AnyObject) -> Option<String> {
    // SAFETY: a web view answers its history.
    let history: Option<Retained<AnyObject>> = unsafe { msg_send![page, backForwardList] };
    // SAFETY: a history answers its current entry or nil.
    let entry: Option<Retained<AnyObject>> = unsafe { msg_send![&*history?, currentItem] };
    address(&*entry?).filter(|url| url != BLANK)
}

impl LoadWatch {
    pub(super) fn on(
        frame: &PageFrame,
        on_load: OnLoad,
    ) -> Option<Retained<Self>> {
        let page = frame.page.view().subviews().firstObject()?;
        // SAFETY: the frame's one view is the web view, which answers its delegate or nil.
        let inner: Option<Retained<AnyObject>> = unsafe { msg_send![&*page, navigationDelegate] };
        let this = Self::alloc(frame.main_thread).set_ivars((inner?, on_load));
        // SAFETY: `init` is NSObject's designated initializer.
        let this: Retained<Self> = unsafe { msg_send![super(this), init] };
        // SAFETY: the web view holds its delegate weakly, so the caller keeps this one alive.
        let () = unsafe { msg_send![&*page, setNavigationDelegate: &*this] };
        Some(this)
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::ptr;
    use std::rc::Rc;

    use objc2::rc::Allocated;
    use objc2::{MainThreadMarker, sel};
    use objc2_foundation::{NSInteger, NSString, NSURLErrorDomain, NSURLErrorTimedOut};
    use objc2_ui_kit::UIView;

    use super::*;
    use crate::ios::page::test_support::parentless;

    const URL: &str = "https://a.test/";
    const INTERRUPTED: NSInteger = 102;

    type Delegate = RefCell<Option<Retained<AnyObject>>>;

    define_class!(
        #[unsafe(super(UIView))]
        #[thread_kind = MainThreadOnly]
        #[ivars = Delegate]
        struct FakePage;

        impl FakePage {
            #[unsafe(method_id(navigationDelegate))]
            fn delegate(&self) -> Option<Retained<AnyObject>> {
                self.ivars().borrow().clone()
            }

            #[unsafe(method(setNavigationDelegate:))]
            fn set_delegate(&self, delegate: &AnyObject) {
                // SAFETY: the delegate is a live object.
                let held = unsafe { Retained::retain(ptr::from_ref(delegate).cast_mut()) };
                self.ivars().replace(held);
            }

            #[unsafe(method_id(URL))]
            fn url(&self) -> Option<Retained<NSURL>> {
                NSURL::URLWithString(&NSString::from_str(URL))
            }

            #[unsafe(method(webView:didFinishNavigation:))]
            fn finished(
                &self,
                _page: &AnyObject,
                _load: Option<&AnyObject>,
            ) {}
        }
    );

    fn fake(
        delegate: Option<Retained<AnyObject>>,
        main_thread: MainThreadMarker,
    ) -> Retained<FakePage> {
        let this: Allocated<FakePage> = FakePage::alloc(main_thread);
        let this = this.set_ivars(RefCell::new(delegate));
        // SAFETY: `init` of an allocated view returns that view.
        unsafe { msg_send![super(this), init] }
    }

    fn error(
        domain: &NSString,
        code: NSInteger,
    ) -> Retained<NSError> {
        NSError::new(code, domain)
    }

    #[test]
    fn a_load_is_told_from_its_begin_and_the_page_s_first_delegate_still_hears_it() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        let first = fake(None, main_thread);
        let page = fake(
            Some(first.into_super().into_super().into_super().into()),
            main_thread,
        );
        frame.page.view().addSubview(&page);
        let heard = Rc::new(RefCell::new(Vec::new()));
        let log = Rc::clone(&heard);
        let on_load = OnLoad::new(move |load| log.borrow_mut().push(load));
        let watch = LoadWatch::on(&frame, on_load).unwrap();
        let load = None::<&AnyObject>;
        // SAFETY: the delegate's own method, with live objects.
        let () =
            unsafe { msg_send![&*watch, webView: &*page, didStartProvisionalNavigation: load] };
        assert_eq!(*heard.borrow(), [PageLoad::Begun(URL.to_owned())]);
        let told = [
            sel!(webView:didFinishNavigation:),
            sel!(webView:didCommitNavigation:),
        ];
        let told = told.map(|selector| watch.respondsToSelector(selector));
        assert_eq!(told, [true, false], "the first delegate's, and nobody's");
    }

    #[test]
    fn a_load_that_ended_without_its_page_says_why() {
        // SAFETY: Foundation exports this name for the whole run.
        let network = unsafe { NSURLErrorDomain };
        let webkit = NSString::from_str(WEBKIT);
        let late = error(network, NSURLErrorTimedOut);
        let why = PageLoad::Failed(late.localizedDescription().to_string());
        let over = PageLoad::Over(URL.to_owned());
        let shown = || Some(URL.to_owned());
        let cases = [
            (late.clone(), shown(), Some(why)),
            (error(network, NSURLErrorCancelled), shown(), None),
            (error(&webkit, INTERRUPTED), shown(), Some(over)),
        ];
        for (error, shown, want) in cases {
            assert_eq!(end_of(&error, shown), want, "{error:?}");
        }
        let first = end_of(&error(&webkit, INTERRUPTED), None);
        assert!(matches!(first, Some(PageLoad::Failed(_))), "{first:?}");
    }
}
