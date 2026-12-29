# plugin-sdk

What you need to make a plugin for [`ribotic`](https://github.com/ribotic/cli), the
command line of Ribotic. A plugin `greet` gives its users the command `ribotic greet`.

A plugin is one program per platform, in any language. A release of it is a directory or
a GitHub release with

| File | What it is |
| --- | --- |
| `ribotic-greet-linux-amd64` and so on | the programs, one per platform |
| `manifest.json` | the name, version and commands, and the SHA-256 of each program |
| `manifest.json.sig` | the signature of the manifest, with your key |

`ribotic` starts nothing without a manifest that is signed by somebody its user trusts.

> This is new. The files and the Go packages can change until version 1.0.0.

## Make a plugin

You need Go 1.27 for the tool that makes the manifest:

    go install github.com/ribotic/plugin-sdk/cmd/ribotic-plugin@main

1. Write the program. [`example/hello`](example/hello) is one, and
   [docs/protocol.md](docs/protocol.md) says how `ribotic` starts it.
2. Describe it in `plugin.json`. `hello` and `image` are names of Ribotic: choose another.

       {
         "name": "greet",
         "summary": "Greets people",
         "commands": [{ "name": "say", "summary": "Say hello to a name" }]
       }

3. Build it for each platform as `dist/ribotic-greet-OS-ARCH`, with `.exe` for windows.
   OS and ARCH are the names that Go uses, such as `linux` and `arm64`.
   Go programs contain modules whose licenses ask for their text to go with the program.
   `ribotic-plugin licenses --out licenses.txt .` collects them, and
   [`example/hello`](example/hello/main.go) shows how the program can carry and print them.
4. Make a key once. Keep `greet.key` secret, and give `greet.key.pub` to your users.

       ribotic-plugin keygen --out greet.key

5. Make the release, for each version:

       ribotic-plugin pack --version 1.0.0 dist
       ribotic-plugin sign --key greet.key dist
       ribotic-plugin verify --key greet.key.pub dist

Put the files of `dist` in one place: a directory, or a web server with https. Your users
then do this once:

    ribotic plugin trust greet --key greet.key.pub
    ribotic plugin install greet --from https://example.com/greet

The key counts for `greet` only. `ribotic plugin update greet` looks in the same place for
a newer version.

If you lose the key, or somebody else has it, make a new one and tell your users to run
`ribotic plugin untrust greet` and to trust the new key.

## The release workflow

[`release.yml`](.github/workflows/release.yml) is how Ribotic releases `ribotic` and its
own plugins. There is no key: Sigstore signs for the identity of the workflow, and the
signature has the repository and the tag in it. The job that builds cannot sign, and the
job that signs does not run the code of the plugin.

Call the workflow by a tag `vX.Y.Z` of this repository. A release that was signed by a
branch or a commit of it does not pass the check, because the tag is what `ribotic` knows.

[`image.yml`](.github/workflows/image.yml) publishes the container images of `ribotic`
itself. It downloads the release, checks it, and copies the programs into
[a base without a shell](image/cli/Dockerfile), or into
[one with tools for development](image/cli-dev/Dockerfile).

`ribotic` takes such a release only for the plugins of Ribotic. For any other plugin it
takes a key.

## Go packages

| Package | What it does |
| --- | --- |
| `manifest` | reads, checks and writes `manifest.json` |
| `trust` | checks who signed a manifest, and signs with an Ed25519 key |
| `sigstore` | checks a release that a GitHub Actions workflow signed |

`ribotic` uses the same packages, so what `ribotic-plugin verify` takes, `ribotic` takes.

## Licence

[Apache 2.0](LICENSE). See [SECURITY.md](SECURITY.md) to report a vulnerability.
