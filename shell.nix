{
  pkgs ? import <nixpkgs> { },
}:

pkgs.mkShell {
  packages = [
    pkgs.go
    pkgs.git
    pkgs.lsof
    pkgs.unzip
    pkgs.zip
  ];
}
