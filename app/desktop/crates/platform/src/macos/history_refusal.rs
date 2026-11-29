#![expect(unsafe_code, reason = "an Objective-C navigation delegate")]

use block2::Block;
use objc2::rc::Retained;
use objc2::runtime::{AnyObject, ProtocolObject, Sel};
use objc2::{DefinedClass as _, MainThreadOnly, define_class, msg_send};
use objc2_app_kit::NSView;
use objc2_foundation::{NSObject, NSObjectProtocol};
use objc2_web_kit::{
    WKNavigationAction, WKNavigationActionPolicy, WKNavigationDelegate, WKNavigationType, WKWebView,
};

type Verdict = Block<dyn Fn(WKNavigationActionPolicy)>;
type Delegate = Retained<ProtocolObject<dyn WKNavigationDelegate>>;

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = Delegate]
    #[derive(Debug)]
    pub struct HistoryRefusal;

    impl HistoryRefusal {
        #[unsafe(method(respondsToSelector:))]
        fn responds_to(&self, selector: Sel) -> bool {
            // SAFETY: NSObject implements `respondsToSelector:` with this signature.
            let own: bool = unsafe { msg_send![super(self), respondsToSelector: selector] };
            own || self.ivars().respondsToSelector(selector)
        }

        #[unsafe(method(forwardingTargetForSelector:))]
        fn forwarding_target(&self, _selector: Sel) -> *const AnyObject {
            let inner: &AnyObject = self.ivars().as_ref();
            inner
        }
    }

    // SAFETY: NSObjectProtocol has no requirements beyond NSObject's.
    unsafe impl NSObjectProtocol for HistoryRefusal {}

    // SAFETY: the one method declared here has the protocol's signature.
    unsafe impl WKNavigationDelegate for HistoryRefusal {
        #[unsafe(method(webView:decidePolicyForNavigationAction:decisionHandler:))]
        fn decide(
            &self,
            view: &WKWebView,
            action: &WKNavigationAction,
            verdict: &Verdict,
        ) {
            // SAFETY: WebKit hands the delegate a live action on the main thread.
            if refuses(unsafe { action.navigationType() }) {
                verdict.call((WKNavigationActionPolicy::Cancel,));
                return;
            }
            // SAFETY: the arguments are the ones WebKit gave this delegate.
            unsafe {
                self.ivars()
                    .webView_decidePolicyForNavigationAction_decisionHandler(view, action, verdict);
            }
        }
    }
);

fn refuses(kind: WKNavigationType) -> bool {
    kind == WKNavigationType::BackForward
}

impl HistoryRefusal {
    #[must_use]
    pub fn on(view: &NSView) -> Option<Retained<Self>> {
        let view = view.downcast_ref::<WKWebView>()?;
        // SAFETY: the delegate is read on the main thread, which owns every NSView.
        let inner = unsafe { view.navigationDelegate() }?;
        let this = Self::alloc(view.mtm()).set_ivars(inner);
        // SAFETY: `init` is NSObject's designated initializer.
        let this: Retained<Self> = unsafe { msg_send![super(this), init] };
        // SAFETY: the view holds its delegate weakly, so the caller keeps this one alive.
        unsafe { view.setNavigationDelegate(Some(ProtocolObject::from_ref(&*this))) };
        Some(this)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_walk_through_history_is_refused() {
        assert!(refuses(WKNavigationType::BackForward));
        for allowed in [
            WKNavigationType::LinkActivated,
            WKNavigationType::Reload,
            WKNavigationType::Other,
        ] {
            assert!(!refuses(allowed), "{allowed:?}");
        }
    }
}
