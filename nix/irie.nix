{ src
, lib
, buildGoModule
, go_1_26
, makeWrapper
, tmux
}:

let
  stableBin = ''
    case "''${IRIE_BIN-}" in
      "" | ${builtins.storeDir}/*)
        case $0 in
          ${builtins.storeDir}/*) ;;
          /*) export IRIE_BIN="$0" ;;
          */*) export IRIE_BIN="$PWD/$0" ;;
        esac ;;
    esac'';
in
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
  #
  # IRIE_BIN: Irie writes its own path into every agent's hooks, and
  # without IRIE_BIN that is the store path of .irie-wrapped, a build that
  # a garbage collection removes once nothing running uses it. Run by a
  # path outside the store, such as ~/.nix-profile/bin/irie, the wrapper
  # names that path instead: agents then report through the profile's
  # irie, which follows upgrades as the installer's ~/.local/bin/irie does,
  # and `irie setup` finds itself on PATH. It replaces an IRIE_BIN that
  # names a store path, as in the panes of agents started before, and keeps
  # any other. Run from the store (nix run), it leaves IRIE_BIN alone. nix/gc-test.sh checks it through an upgrade and
  # a garbage collection.
  postFixup = ''
    wrapProgram $out/bin/irie \
      --prefix PATH : ${lib.makeBinPath [ tmux ]} \
      --run ${lib.escapeShellArg stableBin}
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
