# Slash Commands Help

This document outlines the available slash commands in the TUI.

## General Commands

- **/help**: Displays this help page.
- **/version**: Shows the current version and git commit information.
- **/cd <directory>**: Changes the current working directory.
- **/clear**: Clears the current conversation and associated database entries for the thread.

## Conversation Management

- **/compact**: Compacts the conversation history.
- **/undo <N>**: Undoes the last N messages in the conversation.
- **/list_jobs**: Lists the current background jobs.

## Role and Skill Management

- **/role <role_name>**: Sets the current role for the session.
- **/skill <name>**: Adds a new skill or removes an existing one.

## Thinking & Debugging

- **/think <value>**: Sets or toggles the 'think' mode (e.g., `true`/`false`).
- **/hide <type>**: Toggles the display of various information:
    - `/hide think`: Toggles the display of thinking process.
    - `/hide calls`: Toggles the display of tool calls.
    - `/hide toolout`: Toggles the display of tool output.
    - `/hide usage`: Toggles the display of usage statistics.
- **/debug**: Toggles the debug mode (cycling through debug settings).

## Data & Prompt Management

- **/load <file_path>**: Loads content from a specified file into the current prompt suffix.

## Image & Approval Handling

- **/attach <image_path> / /image <image_path>**: Adds a file as a pending attachment for the next message.
- **/approve <ID> / /deny <ID>**: Approves or denies a pending request identified by its UUID.