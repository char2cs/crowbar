#[path = "support/computer.rs"]
mod computer;
#[path = "../../../../crates/transport/tests/support/http_daemon.rs"]
mod http_daemon;
#[path = "support/shelf.rs"]
mod shelf;
#[path = "../../../../crates/transport/tests/support/real_infra/street.rs"]
mod street;
#[path = "../../../../crates/transport/tests/support/real_infra/tls_host.rs"]
mod tls_host;
#[path = "support/walk.rs"]
mod walk;

use gpui::TestAppContext;
use protocol::HostId;
use sheet::{Alert, Answer, Frame, Request};
use tokio::sync::mpsc::unbounded_channel;
use transport::{Endpoint, PairingLink, fingerprint_of};
use welcome::{Event, Start};

use crate::computer::{NOT_NOW, RIGHT, SILENT, USED, computer};
use crate::http_daemon::{arrival, telling};
use crate::street::Address;
use crate::walk::{Built, Town, Walk};

const PLUS: Frame = Frame {
    x: 31.0,
    y: 700.0,
    width: 26.0,
    height: 26.0,
};
const CONNECTED: &str = "Studio Mac is connected";
const REVOKED: &str = "/v1/clients/c1";
const PAIR: &str = "/v1/pair";
const NEW_CODE: &str = "It was used already, or its time ran out. For a new one, open Settings on the computer, then Devices, and press Add a device. No screen there? Run crowbar pair.";
const LOOKING: &str = "Scan the code";
const TURNED_AWAY: &str = "The computer turned this device away. Wait a moment, then try again.";
const SLEEPS: &str = "It may be asleep, on another network, or have device connections off. Check it, then try again.";

fn scanned(
    town: &Town,
    addresses: &[Address],
    code: &str,
) -> String {
    town.street.link_text(addresses, code)
}

fn type_the_address(
    walk: &mut Walk<'_>,
    address: &str,
) {
    walk.press("connect");
    walk.press("type");
    walk.write(address);
    walk.press("continue");
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn one_scans_a_code_picks_a_space_and_the_app_opens_there(cx: &mut TestAppContext) {
    let town = Town::open(computer()).unwrap();
    let mut walk = Walk::begin(Start::First, &town, cx).unwrap();
    walk.shelf.has(&["Home", "Work"]);
    walk.press("connect");
    walk.read("https://example.com".to_owned());
    assert_eq!(walk.label_of("title"), LOOKING);
    walk.read(scanned(&town, &[Address::Nobody, Address::Right], RIGHT));
    walk.until_label("title", CONNECTED).await;
    assert_eq!(walk.asked().last(), Some(&&Request::CloseCamera));
    assert_eq!(walk.label_of("open"), "Open Home");
    walk.swipe(-300.0);
    assert_eq!(walk.label_of("open"), "Open Work");
    walk.give_place(PLUS);
    walk.press("open");
    let host = walk.paired().expect("it is paired");
    let opened = Event::Open {
        host: host.clone(),
        space: "work".to_owned(),
    };
    assert_eq!(walk.told[walk.told.len() - 2..], [opened, Event::Closed]);
    let kept = town.registry.known(&host).expect("it is kept");
    assert_eq!(kept.name(), Some("Studio Mac"));
    assert_eq!(kept.endpoint().to_string(), town.street.right.endpoint());
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn one_types_the_address_compares_the_fingerprint_and_types_the_code(
    cx: &mut TestAppContext
) {
    let town = Town::open(computer()).unwrap();
    let mut walk = Walk::begin(Start::First, &town, cx).unwrap();
    type_the_address(&mut walk, &town.street.right.endpoint());
    walk.until_label("title", "Is this the one?").await;
    let shown = walk.label_of("fingerprint");
    let whole = fingerprint_of(&town.street.right.cert_der);
    assert!(whole.ends_with(&shown), "{shown} is not in {whole}");
    assert_eq!(shown.replace(' ', "").len(), 24);
    walk.press("matches");
    type_the_code(&mut walk, &town.street.right.endpoint()).await;
}

async fn type_the_code(
    walk: &mut Walk<'_>,
    address: &str,
) {
    walk.write("48a2-9");
    let code = walk.value_of("code");
    assert_eq!(code.as_deref(), Some("4829"), "only digits count");
    walk.press("back");
    walk.press("back");
    let typed = walk.value_of("address");
    assert_eq!(typed.as_deref(), Some(address), "it is still there");
    walk.press("continue");
    walk.until_label("title", "Is this the one?").await;
    walk.press("matches");
    walk.write("13");
    walk.until_label("title", CONNECTED).await;
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn spaces_show_up_when_they_arrive(cx: &mut TestAppContext) {
    const CASES: [(&[&str], &str); 3] = [
        (
            &[],
            "It has no spaces yet. Add one on the computer and it shows up here.",
        ),
        (&["Home"], "It has one space."),
        (&["Home", "Work"], "Swipe to the space you want to open."),
    ];
    let town = Town::open(computer()).unwrap();
    let mut walk = Walk::begin(Start::First, &town, cx).unwrap();
    walk.press("connect");
    walk.read(scanned(&town, &[Address::Right], RIGHT));
    walk.until_label("title", CONNECTED).await;
    assert_eq!(walk.label_of("note"), "Connecting");
    for (names, wanted) in CASES {
        walk.shelf.has(names);
        walk.refresh();
        assert_eq!(walk.label_of("note"), wanted, "{names:?}");
    }
    walk.press("open");
    assert!(walk.has_closed());
}

struct Failure {
    addresses: &'static [Address],
    code: &'static str,
    title: &'static str,
    note: &'static str,
    ways: &'static [&'static str],
}

const FAILURES: [Failure; 4] = [
    Failure {
        addresses: &[Address::Nobody],
        code: RIGHT,
        title: "Can\u{2019}t reach Studio Mac",
        note: SLEEPS,
        ways: &["again", "type"],
    },
    Failure {
        addresses: &[Address::AnotherComputer],
        code: RIGHT,
        title: "Can\u{2019}t reach Studio Mac",
        note: "Another computer answered in its place. Check that both are on the same network, or get a new code.",
        ways: &["again", "type"],
    },
    Failure {
        addresses: &[Address::Right],
        code: USED,
        title: "That code can\u{2019}t be used any more",
        note: NEW_CODE,
        ways: &["type"],
    },
    Failure {
        addresses: &[Address::Right],
        code: NOT_NOW,
        title: "Can\u{2019}t reach Studio Mac",
        note: TURNED_AWAY,
        ways: &["again", "type"],
    },
];

async fn fail_by_link(
    failure: &Failure,
    cx: &mut TestAppContext,
) -> Built<()> {
    let town = Town::open(computer())?;
    let mut walk = Walk::begin(Start::First, &town, cx)?;
    walk.press("connect");
    walk.read(scanned(&town, failure.addresses, failure.code));
    walk.until_label("note", failure.note).await;
    assert_eq!(walk.label_of("title"), failure.title, "{}", failure.code);
    let ids = walk.ids();
    for way in failure.ways {
        assert!(ids.iter().any(|id| id == way), "{way} is not in {ids:?}");
    }
    assert!(town.known().is_empty(), "nothing is left behind");
    walk.read(scanned(&town, &[Address::Right], RIGHT));
    walk.until_label("title", CONNECTED).await;
    Ok(())
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_scanned_code_that_fails_says_why_and_the_next_one_is_taken(cx: &mut TestAppContext) {
    for failure in &FAILURES {
        fail_by_link(failure, cx).await.unwrap();
    }
}

const TYPED: [(&str, &str); 2] = [
    (
        USED,
        "That code didn\u{2019}t work. It may be mistyped or too old. Get a new one on the computer.",
    ),
    (
        NOT_NOW,
        "Can\u{2019}t reach 127.0.0.1. The computer turned this device away. Wait a moment, then try again.",
    ),
];

async fn fail_by_code(
    (code, wanted): (&str, &str),
    cx: &mut TestAppContext,
) -> Built<()> {
    let town = Town::open(computer())?;
    let mut walk = Walk::begin(Start::First, &town, cx)?;
    type_the_address(&mut walk, &town.street.right.endpoint());
    walk.until_label("title", "Is this the one?").await;
    walk.press("matches");
    walk.write(code);
    walk.until_label("note", wanted).await;
    let is_spent = code == USED;
    let left = walk.value_of("code").unwrap_or_default();
    assert_eq!(left.is_empty(), is_spent, "{left}");
    assert_eq!(walk.find("again").is_none(), is_spent, "{code}");
    Ok(())
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_typed_code_that_fails_says_why(cx: &mut TestAppContext) {
    for case in TYPED {
        fail_by_code(case, cx).await.unwrap();
    }
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_typed_address_may_be_silent_or_another_computers(cx: &mut TestAppContext) {
    let town = Town::open(computer()).unwrap();
    let mut walk = Walk::begin(Start::First, &town, cx).unwrap();
    type_the_address(&mut walk, &town.street.endpoint(Address::Nobody));
    let silent = format!("Can\u{2019}t reach 127.0.0.1. {SLEEPS}");
    walk.until_label("note", &silent).await;
    assert_eq!(walk.label_of("continue"), "Try again");
    walk.press("back");
    let mut walk = Walk::begin(Start::First, &town, cx).unwrap();
    type_the_address(&mut walk, &town.street.another.endpoint());
    walk.until_label("title", "Is this the one?").await;
    walk.press("differs");
    let another = "Then this address leads to another computer. Check it.";
    assert_eq!(walk.label_of("note"), another);
    let typed = walk.value_of("address");
    assert_eq!(typed, Some(town.street.another.endpoint()));
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn cancelling_while_it_connects_leaves_nothing_behind(cx: &mut TestAppContext) {
    let (tell, mut arrived) = unbounded_channel();
    let town = Town::open(telling(tell, computer())).unwrap();
    let mut walk = Walk::begin(Start::Add { from: PLUS }, &town, cx).unwrap();
    walk.read(scanned(&town, &[Address::Right], SILENT));
    arrival(&mut arrived, PAIR).await;
    assert_eq!(walk.label_of("note"), "Connecting");
    walk.press("back");
    assert!(walk.has_closed());
    assert!(town.known().is_empty() && walk.paired().is_none());
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_code_that_was_taken_while_one_leaves_leaves_no_device_behind(cx: &mut TestAppContext) {
    let (tell, mut arrived) = unbounded_channel();
    let town = Town::open(telling(tell, computer())).unwrap();
    let mut walk = Walk::begin(Start::Add { from: PLUS }, &town, cx).unwrap();
    walk.read(scanned(&town, &[Address::Right], RIGHT));
    arrival(&mut arrived, PAIR).await;
    walk.press("back");
    assert!(walk.has_closed() && walk.paired().is_none());
    arrival(&mut arrived, REVOKED).await;
    assert_eq!(town.known(), []);
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_computer_that_goes_away_is_tried_again(cx: &mut TestAppContext) {
    let (tell, mut arrived) = unbounded_channel();
    let town = Town::open(telling(tell, computer())).unwrap();
    let mut walk = Walk::begin(Start::Add { from: PLUS }, &town, cx).unwrap();
    walk.read(scanned(&town, &[Address::Right], SILENT));
    arrival(&mut arrived, PAIR).await;
    town.street.right.close_connections();
    walk.until_label("title", "Can\u{2019}t reach Studio Mac")
        .await;
    walk.press("again");
    arrival(&mut arrived, PAIR).await;
    assert_eq!(walk.label_of("note"), "Connecting");
    assert_eq!(town.street.right.requests().len(), 4, "it was asked twice");
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_host_that_lost_its_key_keeps_its_place(cx: &mut TestAppContext) {
    let town = Town::open(computer()).unwrap();
    let host = HostId::new("host-1").unwrap();
    let old = Endpoint::parse(&town.street.right.endpoint()).unwrap();
    let kept = town.registry.insert(host.clone(), old);
    town.runtime.block_on(kept).unwrap();
    let start = Start::Again {
        host: host.clone(),
        from: PLUS,
    };
    let mut walk = Walk::begin(start, &town, cx).unwrap();
    walk.read(scanned(&town, &[Address::Right], RIGHT));
    walk.until_label("title", CONNECTED).await;
    assert_eq!(walk.paired(), Some(host));
    assert_eq!(town.known().len(), 1);
}

fn question(walk: &Walk<'_>) -> Alert {
    let asked = walk.asked().into_iter().rev();
    let mut alerts = asked.filter_map(|request| match request {
        Request::Alert(alert) => Some(alert.clone()),
        _ => None,
    });
    alerts.next().unwrap_or_else(|| Alert {
        id: String::new(),
        title: String::new(),
        message: None,
        field: None,
        buttons: Vec::new(),
    })
}

fn say(
    walk: &mut Walk<'_>,
    title: &str,
) {
    let alert = question(walk);
    assert_eq!(alert.title, "Connect to Studio Mac?", "it asks first");
    let button = alert.buttons.iter().find(|button| button.title == title);
    let button = button.map_or_else(String::new, |button| button.id.clone());
    walk.answer(&Answer::PressButton {
        button,
        alert: alert.id,
        text: None,
    });
}

const OLD_KEY: &str =
    r#"{"token":"tok-0","pin":"0000000000000000000000000000000000000000000000000000000000000000"}"#;

type Come = fn(&mut Walk<'_>, &str);

type Coming = (&'static str, Come, (&'static str, usize));

const COMES: [Coming; 2] = [
    (
        "scanned",
        |walk, link| walk.read(link.to_owned()),
        ("tok-1", 1),
    ),
    ("sent from outside", follow, ("tok-0", 2)),
];

fn follow(
    walk: &mut Walk<'_>,
    link: &str,
) {
    if let Ok(link) = PairingLink::parse(link) {
        walk.open_link(link);
    }
    say(walk, "Connect");
}

async fn pair_again_with_another_key(
    (how, come, wanted): Coming,
    cx: &mut TestAppContext,
) -> Built<()> {
    let town = Town::open(computer())?;
    let host = HostId::new("host-1")?;
    let old = Endpoint::parse(&town.street.right.endpoint())?;
    let kept = town.registry.insert(host.clone(), old);
    town.runtime.block_on(kept)?;
    town.tokens.set("host-1", OLD_KEY)?;
    let start = Start::Again { host, from: PLUS };
    let mut walk = Walk::begin(start, &town, cx)?;
    come(&mut walk, &scanned(&town, &[Address::Right], RIGHT));
    walk.until_label("title", CONNECTED).await;
    let key = town.tokens.load_entry("host-1")?.ok_or("no key")?;
    let has_key = |token: &str| key.contains(token);
    assert!(has_key(wanted.0), "{how}");
    assert_eq!(town.known().len(), wanted.1, "{how}");
    Ok(())
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn only_a_scanned_code_may_bring_a_new_key(cx: &mut TestAppContext) {
    for come in COMES {
        pair_again_with_another_key(come, cx).await.unwrap();
    }
}

#[gpui::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_link_from_outside_asks_before_it_connects(cx: &mut TestAppContext) {
    let town = Town::open(computer()).unwrap();
    let link = town.street.link(&[Address::Right], RIGHT).unwrap();
    let mut refused = Walk::begin(Start::Link, &town, cx).unwrap();
    refused.open_link(link.clone());
    say(&mut refused, "Cancel");
    assert!(refused.has_closed());
    assert!(town.street.right.requests().is_empty(), "nothing was sent");
    let mut walk = Walk::begin(Start::Link, &town, cx).unwrap();
    walk.open_link(link.clone());
    say(&mut walk, "Connect");
    walk.until_label("title", CONNECTED).await;
    let mut opened = Walk::begin(Start::First, &town, cx).unwrap();
    opened.open_link(link);
    say(&mut opened, "Connect");
    opened.until_label("title", CONNECTED).await;
    assert_eq!(town.known().len(), 1, "it is the same computer");
}
