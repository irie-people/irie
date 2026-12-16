{ src
, lib
, buildGoModule
, go_1_26
, makeWrapper
, tmux
}:

(buildGoModule.override { go = go_1_26; }) {
  pname = "irie";
  version = "1.15.0"; # x-release-please-version

  inherit src;

  vendorHash = "sha256-Zb/zXj/b5/pSYG4ShfnI9qkFt9u+B/L6ssFc4voY+IU=";

  subPackages = [ "cmd/irie" ];

  # As tools/release.sh builds the downloads.
  env.CGO_ENABLED = 0;
  env.GOFLAGS = "-trimpath";
  ldflags = [ "-s" "-w" ];

  nativeBuildInputs = [ makeWrapper ];

  # tmux is the one runtime dep irie always shells out to; wrap it onto
  # PATH so `irie setup` doesn't try (and fail on NixOS) to install it.
  # The agent CLI (claude, codex, …) is user-chosen and user-installed.
  postFixup = ''
    wrapProgram $out/bin/irie \
      --prefix PATH : ${lib.makeBinPath [ tmux ]}
  '';

  doCheck = false;

  meta = {
    description = "Run every coding agent you have, side by side, in one calm view";
    homepage = "https://github.com/irie-people/irie";
    license = lib.licenses.asl20;
    mainProgram = "irie";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
