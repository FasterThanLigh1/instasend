import type { Texts } from "./vietnamese";

export const english: Texts = {
  gettingCode: "Getting a code…",
  ownCode: "This device's code",
  id: "ID",
  password: "Password",
  ownQrCode: "This device's QR code",
  scanWithCamera: "Scan with the Camera app on the other phone.",
  getNewCode: "Get a new code",
  reconnecting: "Reconnecting…",
  enterOtherCode: "Enter the other device's code",
  connect: "Connect",
  cancel: "Cancel",
  waitingForHost: "Waiting for the other device to accept. The other person needs to have Instasend open.",
  deviceWantsToConnect: "A device wants to connect",
  acceptDevice: "Accept",
  declineDevice: "Decline",
  connecting: "Connecting the two devices…",
  tryAgain: "Try again",
  keepScreenOn: "Keep the screen on so the connection isn't lost.",

  sendFile: "Send a file",
  connected: "Connected",
  chooseFile: "Choose a file",
  sendProgress: "Sending progress",
  waitingForReceiver: "Waiting for the other device to agree",
  sending: (percent) => `Sending ${percent}%`,
  sent: "Sent",

  receiveFile: "Receive a file",
  fileOffered: "The other device wants to send this file",
  acceptFile: "Receive",
  declineFile: "Don't receive",
  receiveProgress: "Receiving progress",
  receiving: (percent) => `Receiving ${percent}%`,
  received: "Received",
  nothingReceived: "Files from the other device appear here.",

  filesToSave: "Files to save",
  download: "Download",
  downloadNamed: (fileName) => `Download ${fileName}`,
  saved: "I've saved it",
  savedNamed: (fileName) => `I've saved ${fileName}, remove it from the page`,

  codeNotices: {
    passwordChanged: "The password changed because someone entered it wrong too many times. Use the new password above.",
    codeLost: "The old code no longer works. Send the new code above to the other person.",
  },

  problems: {
    serverUnreachable: "Can't reach the server. Check that it is running and that this device has Wi-Fi.",
    openInOtherTab: "This code is being used in another tab. Get a new code to use this tab.",
    roomExpired: "The code expired because no device connected. Get a new code to continue.",
    peerLeft: "The other device left. Get a new code to connect again.",
    cannotConnect:
      "The two devices couldn't connect. Check that both use the same Wi-Fi, not guest Wi-Fi, and that the browser is allowed to access the local network.",
    connectionLost:
      "The connection to the other device was lost. Keep this page open on both devices, then get a new code.",
    wrongCredentials: "The ID or password is wrong. Check the code on the other device.",
    blocked: "Too many wrong tries. Ask the other person to press Get a new code, then enter that code.",
    roomFull: "The other device is connected to another device. Get a new code on that device.",
    declined: "The other device declined the connection.",
    invalidMessage: "The page sent something the server didn't understand. Reload the page.",
    notAllowed: "This no longer works. Get a new code and try again.",
    rateLimited: "Too many requests from this network. Try again in a minute.",
    serverError: "The server had a problem. Try again in a few minutes.",
  },

  sendErrors: {
    tooLarge: "The file is larger than 100 MB. Choose a smaller file.",
    declined: "The other device didn't accept this file.",
    notEnoughSpace: "The other device has unsaved files and not enough room. Save them there, then send again.",
    unreadable: "Can't read the file. Check that it is still on this device, then choose it again.",
    receiverFailed: "The other device had a problem receiving the file. Send it again.",
    connectionLost: "Connection lost. The file was not fully sent.",
  },

  receiveErrors: {
    notEnoughSpace:
      "Not enough room to receive this file. Save the files below, press I've saved it, then ask the other person to send it again.",
    invalidData: "The received file is damaged. Ask the other person to send it again.",
    senderStopped: "The other device stopped sending. The file was not fully received.",
    connectionLost: "Connection lost. The file was not fully received.",
  },
};
