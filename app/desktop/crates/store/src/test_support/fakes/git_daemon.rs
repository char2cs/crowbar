pub(crate) fn git_daemon() -> std::sync::Arc<daemonapi::FakeDaemon> {
    let daemon = daemonapi::FakeDaemon::shared();
    daemon.ok(
        "GET",
        "/v1/extensions/contributions",
        r#"{"extensions":[{"id":"git","name":"Git",
            "sidebars":[{"id":"changes","title":"Changes","icon":"git-diff","entry":"c.html","when":"folder"}],
            "actions":[
            {"id":"git.add-repo","surface":"space","placement":"menu","on":"always",
             "label":"Import a Repo…","order":"before:new-folder",
             "input":{"directory":{"title":"Add repository","submit":"Add"}}}],
            "folders":{"owner":true,"rename":"git.rename","icon":"git.change-icon",
                       "iconSources":[{"id":"forge","label":"GitHub","icon":"star"}]}}]}"#,
    );
    daemon.ok(
        "GET",
        "/v1/extensions",
        r#"{"extensions":[{"id":"git","desired":"enabled","state":"running","version":"1"}],
            "safeMode":{"active":false,"blamed":[]}}"#,
    );
    daemon.ok("GET", "/v1/permissions", "[]");
    daemon.ok("GET", "/v1/settings", "[]");
    daemon
}
