{
  description = "Irie: run every coding agent you have, side by side.";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    let
      overlay = final: _prev: {
        irie = final.callPackage ./nix/irie.nix { src = self; };
      };
    in
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [ overlay ];
        };
      in
      {
        packages.default = pkgs.irie;
        packages.irie = pkgs.irie;

        apps.default = {
          type = "app";
          program = "${pkgs.irie}/bin/irie";
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go_1_26
            gopls
            gotools
            delve
            tmux
            cargo
            rustc
          ];
        };
      })
    // {
      overlays.default = overlay;
    };
}
