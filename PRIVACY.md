# ZMath Code privacy notice

Effective 21 December 2026. Published by Shafaet Brady Hussain (talktoai).

## Local work

The desktop compiler and local Studio process the files, text and inputs you choose on your device. Studio listens on a random loopback port. Your browser may keep local history or downloads. Exports and native executables stay wherever you save them. Editor buffers last for the current tab. Closing the tab discards unsaved edits. The app has no publisher analytics, advertising or background model requests.

Any ZIP, HTML export and unsealed bytecode can be read by others with access to the file. If you explicitly seal a bytecode build, ZMath stores two key files locally. Run zmath keys to see their paths. Keep secure backups. Deleting either key can make every matching sealed build unrecoverable. Remove saved files through your operating system when no longer needed.

## Packages and editors

The desktop package manager stores the lock file and cached library sources beside your project. Local library paths are omitted from the lock. Adding or updating a pinned GitHub package, or explicitly restoring a missing GitHub dependency with pkg install, requests its metadata and source from raw.githubusercontent.com. GitHub receives the requested repository, path, revision and ordinary network information. Check, run, build, the debugger and the local language server read locked packages offline.

The VS Code extension passes open ZMath text over local pipes to a compiler process. Source, numeric inputs and output may be visible in your terminal. Debugger output can include variable values. The optional symbols lab works offline. Following its research link opens an external site.

## Optional remote runs

The desktop command `zmath ssh` uses your OpenSSH client to send a selected .zm source file, including comments, resolved package sources and numeric arguments, to a server you specify. That server receives and processes the request under its own policies. Your SSH client manages authentication and connection settings. Use only trusted hosts and configuration files. Keep secrets out of source and arguments. The publisher receives no copy from this operation. The interpreter, browser playground and Studio editor cannot initiate this command.

## Optional OpenAI agent

By using the Send to OpenAI button or running zmath ask you choose to transmit the coding task, one selected source file, language instructions, model settings and your own API credential to OpenAI over HTTPS. Only enable repair to also send the failed draft and a compiler or runtime diagnostic in a second request. This can include information you wrote in source comments. Keep personal data, secrets and credentials out of tasks and files. A key entered at the hidden terminal prompt is held for that process only. An environment variable remains under your control. The app does not save a transcript or forward API keys to the publisher.

OpenAI receives normal connection information such as your IP address and may retain data under its own policies. Requests set store to false. This does not guarantee zero retention. See [OpenAI data controls](https://developers.openai.com/api/docs/guides/your-data) and [privacy policy](https://openai.com/policies/privacy-policy/). API fees depend on your account and usage. You can stop using the agent at any time, close Studio and revoke the key through OpenAI.

## GitHub and other tools

GitHub serves the public site, installers and documentation under its [privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement). The browser playground executes in WebAssembly on your device. It contains no cloud agent or key entry. Opening links, using a third-party coding client, running your own exported HTML or installing from Microsoft Store may involve those services and their policies.

## Support

For questions, correction or deletion requests and reports of inappropriate AI content, [contact the developer](https://github.com/ResearchForumOnline/ZMath-Code/issues/new). Issues are public. Describe the problem without personal information, prompts, private source, credentials or harmful content. For private correspondence, request a private contact channel without sharing sensitive details. The publisher has no server copy of your local projects to erase.
