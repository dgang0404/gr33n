# Mirroring gr33n to Gitee (GitHub stays source of truth)

Goal: make gr33n easier to discover on Gitee while development and release checks
remain on [GitHub](https://github.com/dgang0404/gr33n). Account linking enables
GitHub sign-in to Gitee; it does **not** import repositories or establish sync.

## Before publishing

**License selected (2026-09-29):** gr33n uses the GNU Affero General Public
License version 3 only (`AGPL-3.0-only`). [LICENSE](../LICENSE), the
[README summary](../README.md#license) and [CONTRIBUTING](../CONTRIBUTING.md)
now agree. Commit and publish this update on GitHub before importing it to Gitee;
an import of older commits still carries the earlier GPL/AGPL discrepancy.
Do not replace LICENSE or select a different license in Gitee's wizard.

AGPL permits selling copies and commercial hosting subject to its conditions.
Users interacting remotely with a modified version must be prominently offered
its Corresponding Source at no charge. This is not a requirement to submit an
upstream pull request or publish users' farm data. Hosting in China does not
itself require changing the project's license; host policies and local legal
obligations are separate questions. This is general information, not a
jurisdiction-specific legal opinion. Third-party licenses and rights already
granted under earlier releases remain in effect.

- Review the source repository's tracked files **and reachable Git history** for
   credentials, real farm records, database dumps, uploaded receipts/photos and
   personal information. A public import can copy history, not just today's files.
   `.gitignore` does not remove files already committed. Use a history-capable
   secret scanner with redacted output; rotate any exposed credentials before
   publishing. A clean working tree is not a security audit.
- Review `git status --short` before committing. A GitHub import copies the
   commits on GitHub, not uncommitted edits on the local machine. Use deliberate
   staging; do not bundle local configurations or unrelated work into a mirror commit.
- Preserve third-party license notices and keep the same license text on both
   hosts. Do not generate a new README, LICENSE or `.gitignore` during import.
- Keep the hardware-readiness caveats visible in the
   [live-tent plan](plans/phase_218_first_live_tent.plan.md): published source is
   not proof of a qualified unattended farm installation.
- Follow [CONTRIBUTING](../CONTRIBUTING.md) checks for any accompanying code changes.
   Mirroring does not require a platform feature release or a full UI translation.

## First import from GitHub

1. After the checks above, sign in to [Gitee](https://gitee.com). Use the top-right
    **+** menu and look for **Import repository / 导入仓库**. Some versions put
    **Import existing repository / 导入已有仓库** on the new-repository page.
2. Use `https://github.com/dgang0404/gr33n.git` as the source, after confirming
    this is the intended GitHub repository. Choose your Gitee account/organization
    as the owner and `gr33n` as the repository path if it is available.
3. Use the existing project's files and license. A public GitHub repository can
    normally be cloned without a GitHub PAT; Gitee's import flow may impose its
    own authentication requirements. Do not grant broad private-repository or
    webhook permissions merely to copy public code.
4. Review visibility before importing. For a public mirror, select public if
    available, or complete Gitee's public-visibility process after inspection.
    If Gitee requests account verification or repository review, follow the
    account's actual prompts; import completion alone does not prove public access.
5. Wait for import completion, then check the default branch, latest commit,
    README images, LICENSE and any release tags you intend to publish. Git issues,
    pull requests, release attachments and GitHub Actions secrets are not ordinary
    Git data; do not assume they transferred with the repository.
6. Open the public repository URL while logged out. Test an anonymous clone and
    follow the [first-session guide](first-session-after-clone.md) using that clone.
    Record any downloads that still require GitHub or external package registries.

Gitee menus, automatic-mirror availability and account requirements can change.
The [Gitee help site](https://help.gitee.com/) could not be read by the review tool
on 2026-09-29; the steps above are a navigation guide, not a verified account-tier
promise. Check the actual page before enabling sync or granting permissions.

## Keeping the copy current

Start with one-way updates: **GitHub is authoritative; Gitee is the mirror.**
Do not enable bidirectional sync. Review any Gitee contributions and merge them
upstream deliberately, rather than overwriting them or creating divergent branches.

### Manual push from the existing checkout

If import is unavailable, create an **empty** Gitee repository with no generated
files. This path also works for later fast-forward updates to an imported copy.
Copy its SSH clone URL from Gitee and use your real namespace, not your linked
GitHub username unless they are the same.

```bash
git remote
git remote add gitee git@gitee.com:YOUR_GITEE_NAMESPACE/gr33n.git
git push --dry-run gitee main
git push gitee main
```

Keep GitHub as `origin`. If `gitee` already exists, inspect its destination before
changing anything. The example publishes `main` only; push additional reviewed
branches or release tags explicitly. It does not upload uncommitted files.

Add only your **public SSH key** in Gitee's SSH-key settings; the private key
stays on your machine. Verify the server host-key fingerprint against an official
source when connecting for the first time. With HTTPS instead, use a credential
manager or the terminal's secure prompt, never a token embedded in a URL or command.
Never paste passwords, private keys or tokens into chat.

If a push is rejected because histories diverged, stop and inspect the difference.
Do **not** fix that by force-pushing. Avoid `git push --mirror`: it can overwrite
or delete destination refs that are absent from the source.

### Automatic sync later

If Gitee offers a pull/sync option for this account, inspect its source, schedule,
overwrite behavior and permissions before enabling it. One-time import is not
automatic synchronization. Only create a token if the chosen flow requires one,
using the narrowest available scope and an expiry.

Alternatively, add a reviewed GitHub Actions workflow for fast-forward pushes of
`main` and explicitly selected release tags. Store a repository-scoped write key
or token in GitHub Actions secrets, not source control. Start with manual dispatch
before enabling push triggers, and handle divergent history as a failure.
GitHub Actions files being visible on Gitee does not mean Gitee runs those checks.

## Discoverability and contributions

- Add a short Simplified Chinese introduction with the purpose, screenshots,
   deployment link and hardware limitations. A full translated UI can wait.
- Link the actual GitHub and Gitee repositories once the mirror exists; mark
   GitHub as the development/release source and explain how updates reach Gitee.
- Keep English and Chinese license summaries consistent with the resolved
   LICENSE file; do not translate or substitute the official license text.
- State where to submit contributions. If accepting Gitee issues/PRs, monitor
   them and carry accepted changes upstream, so contributors are not ignored.
- Keep vulnerability reports private through the route in
   [SECURITY](../SECURITY.md), not a public issue on either host.
- Keep install instructions honest: a Gitee clone does not mirror container
   images, npm/Python/Go dependencies or Ollama models. Check regional setup
   access before describing deployment as fully available from Gitee alone.

Next input: the intended Gitee repository URL. Complete the publication checks
above first. Credentials are entered directly in Gitee/GitHub or locally, never
in chat.
