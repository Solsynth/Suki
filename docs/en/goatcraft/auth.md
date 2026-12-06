---
title: GoatCraft Auth
description: How to use GoatCraft Auth to log in to the server
---

# GoatCraft Auth

GoatCraft Auth (short for GCA) is an external authentication tool that lets players log in to the GoatCraft server without an official Minecraft account.
It is especially useful for players who do not own an official account but still want to experience GoatCraft.

To use GCA, you need a Minecraft launcher that supports external authentication.
Launchers that support it include:

- PojavLauncher
- HMCL
- ...

You will also need a Solarpass account to authorize GoatCraft Auth for login.

::: info
  GoatCraft Auth is a deployment of the open-source Drasl project. Thanks to the development team for their contributions.
  If you want an external authentication service without the PHP and bloated features of Blessing, take a look at the [Drasl](https://github.com/unmojang/drasl) project.
:::

## Direct Usage of GCA

1. Visit the [GoatCraft Auth](https://authmc.solsynth.dev) website.
2. Click the "Sign in with Solarpass" button.
3. Authorize GoatCraft Auth to access your Solarpass account.
4. Follow the prompts to set a Minecraft username.
    - **Note: If you have previously logged in to GoatCraft using an official account, please link your existing Mojang account here. Otherwise, it may cause player data conflicts and result in loss of gameplay progress.**
      **Refer to the section below, 'Players Who Previously Used Official Login', for more details.**
5. Upon completion, you will receive an MC Token and Username. Make a note of them.
6. Open your Minecraft launcher and navigate to the settings page.
7. Locate the "External Login" or similar option, and enter the MC Token and Username obtained from GCA.
    - The setup process may vary depending on the launcher; please refer to your launcher's documentation.
    - Fill the username field with the character name you set in GCA, and the password field with the MC Token.
    - Set the server address to `authmc.solsynth.dev/authlib-injector`.
8. Save the settings and launch the game. You should now be able to log in to the GoatCraft server using GCA.

## Players Who Previously Used Official Login

Even if you have logged in to GoatCraft with an official Minecraft account before, you can still use GCA. This brings several benefits, including features that interact with Solar Network, and you won't see the "Link your Solarpass account to unlock more features!" prompt when you rejoin the server.

When you reach step 4 above, do not create a new player character. Instead, link your existing Mojang account:

1. On the GCA website, when you see the "Register from an existing account" option, enter the username of your official Minecraft account as prompted.
2. GCA will then ask you to download a skin file, which you need to set as the skin for your official Minecraft account. This is to verify your ownership of the official account.
3. After setting the skin, return to the GCA website and click the "Register" button.
4. You're all set! You can now proceed to step 5 of the previous section to continue with the client configuration.
