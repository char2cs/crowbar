wit_bindgen::generate!({
    path: "../../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
    additional_derives: [PartialEq],
});

mod check;
mod fixture;
mod guest;
mod scenario;

use guest::Roundtrip;

export!(Roundtrip);
