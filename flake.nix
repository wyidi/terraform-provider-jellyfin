{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
    };
  };

  outputs = { ... } @ inputs:
    inputs.flake-parts.lib.mkFlake { inherit inputs; } ({ ... }: {
      systems = [ "x86_64-linux" "aarch64-darwin" "x86_64-darwin" ];

      perSystem = { pkgs, ... }: {
        # Enter development shell with `nix develop -c $SHELL`
        devShells.default = 
          pkgs.mkShell ( with pkgs; {
            packages = [
              go
            ]; 
          }
        );

      };

    }
  );

}
