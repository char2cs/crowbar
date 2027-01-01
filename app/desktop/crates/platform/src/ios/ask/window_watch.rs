#![expect(unsafe_code, reason = "an Objective-C page delegate")]

use std::ptr;

use objc2::rc::Retained;
use objc2::runtime::{AnyObject, Sel};
use objc2::{DefinedClass as _, MainThreadOnly, define_class, msg_send};
use objc2_foundation::{NSObject, NSObjectProtocol, NSURL};

use crate::ios::ask::on_window::OnWindow;
use crate::ios::page::page_frame::PageFrame;

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = (Retained<AnyObject>, OnWindow)]
    #[derive(Debug)]
    pub(super) struct WindowWatch;

    impl WindowWatch {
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

        #[unsafe(method(webView:createWebViewWithConfiguration:forNavigationAction:windowFeatures:))]
        fn window_asked(
            &self,
            _page: &AnyObject,
            _setup: &AnyObject,
            action: &AnyObject,
            _features: &AnyObject,
        ) -> *const AnyObject {
            if let Some(url) = address(action) {
                self.ivars().1.ask(url);
            }
            ptr::null()
        }
    }

    // SAFETY: NSObjectProtocol has no requirements beyond NSObject's.
    unsafe impl NSObjectProtocol for WindowWatch {}
);

fn address(action: &AnyObject) -> Option<String> {
    // SAFETY: WebKit hands over a live navigation action, which has a request.
    let request: Option<Retained<AnyObject>> = unsafe { msg_send![action, request] };
    // SAFETY: a request answers its address or nil.
    let url: Option<Retained<NSURL>> = unsafe { msg_send![&*request?, URL] };
    Some(url?.absoluteString()?.to_string())
}

impl WindowWatch {
    pub(super) fn on(
        frame: &PageFrame,
        on_window: OnWindow,
    ) -> Option<Retained<Self>> {
        let page = frame.page.view().subviews().firstObject()?;
        // SAFETY: the frame's one view is the web view, which answers its delegate or nil.
        let inner: Option<Retained<AnyObject>> = unsafe { msg_send![&*page, UIDelegate] };
        let this = Self::alloc(frame.main_thread).set_ivars((inner?, on_window));
        // SAFETY: `init` is NSObject's designated initializer.
        let this: Retained<Self> = unsafe { msg_send![super(this), init] };
        // SAFETY: the web view holds its delegate weakly, so the caller keeps this one alive.
        let () = unsafe { msg_send![&*page, setUIDelegate: &*this] };
        Some(this)
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use objc2::rc::Allocated;
    use objc2::{MainThreadMarker, sel};
    use objc2_foundation::NSString;
    use objc2_ui_kit::UIView;

    use super::*;
    use crate::ios::page::test_support::parentless;

    const URL: &str = "https://a.test/";

    define_class!(
        #[unsafe(super(UIView))]
        #[thread_kind = MainThreadOnly]
        #[ivars = RefCell<Option<Retained<AnyObject>>>]
        struct FakePage;

        impl FakePage {
            #[unsafe(method_id(UIDelegate))]
            fn delegate(&self) -> Option<Retained<AnyObject>> {
                self.ivars().borrow().clone()
            }

            #[unsafe(method(setUIDelegate:))]
            fn set_delegate(&self, delegate: &AnyObject) {
                // SAFETY: the delegate is a live object.
                let held = unsafe { Retained::retain(ptr::from_ref(delegate).cast_mut()) };
                self.ivars().replace(held);
            }

            #[unsafe(method_id(request))]
            fn request(&self) -> Option<Retained<AnyObject>> {
                // SAFETY: this view is a live object.
                unsafe { Retained::retain(ptr::from_ref::<AnyObject>(self.as_ref()).cast_mut()) }
            }

            #[unsafe(method_id(URL))]
            fn url(&self) -> Option<Retained<NSURL>> {
                NSURL::URLWithString(&NSString::from_str(URL))
            }

            #[unsafe(method(webViewDidClose:))]
            fn closed(&self, _page: &AnyObject) {}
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

    #[test]
    fn a_page_that_asks_for_a_window_gets_none_and_its_address_is_told() {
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
        let on_window = OnWindow::new(move |url| log.borrow_mut().push(url));
        let watch = WindowWatch::on(&frame, on_window).unwrap();
        // SAFETY: the delegate's own method, with live objects.
        let window: *const AnyObject = unsafe {
            msg_send![&*watch, webView: &*page, createWebViewWithConfiguration: &*page, forNavigationAction: &*page, windowFeatures: &*page]
        };
        assert!(window.is_null(), "WebKit opens nothing itself");
        assert_eq!(*heard.borrow(), [URL]);
        assert!(
            watch.respondsToSelector(sel!(webViewDidClose:)),
            "the first delegate's"
        );
        assert!(!watch.respondsToSelector(sel!(webViewDidOpen:)), "nobody's");
    }
}
