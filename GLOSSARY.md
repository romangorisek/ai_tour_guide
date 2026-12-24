# AI Tour Guide

A guide app for travelers: point the camera at something, and the app identifies it and tells you about it.

## Language

**Traveler**:
A person with an account in the app, who uses it to learn about what is in front of them. Every **Capture** belongs to one Traveler.
_Avoid_: User, tourist, visitor

**Sight**:
Something a **Traveler** can point the camera at and get information about. Each Sight is one shared record for all Travelers: every **Capture** of the Eiffel Tower refers to the same Sight. Every Sight has exactly one **Sight Kind**.
_Avoid_: Subject, object, thing, place, POI

**Sight Kind**:
The category of a **Sight**: **Landmark**, **Natural Site** or **Artwork**. The app only gives information about these kinds.
_Avoid_: Type, category, class, tourist spot

**Landmark**:
A **Sight Kind**: a man-made structure or place with a fixed location, such as a building, monument, church, bridge or square. Fame is not required.
_Avoid_: Monument, building, attraction, tourist spot

**Natural Site**:
A **Sight Kind**: a natural feature with a fixed location, such as a beach, waterfall, mountain or viewpoint.
_Avoid_: Nature spot, scenery, tourist spot

**Artwork**:
A **Sight Kind**: a painting, sculpture or other piece of art, usually shown in a museum or public space.
_Avoid_: Art piece, exhibit

**Capture**:
One photo taken by a **Traveler**, together with when and where it was taken, its **Identification** outcome and its **Insight**. A Traveler's Captures make up their history.
_Avoid_: Photo, snapshot, scan, shot, upload

### Signing in

**Sign Up**:
Becoming a **Traveler** by creating an account with an email address and a password.
_Avoid_: Register, registration, create account

**Sign In**:
Proving on one device that you are a particular **Traveler**, so the app acts as them there. The app can't be used without it.
_Avoid_: Log in, login, authenticate

**Sign Out**:
Ending a **Traveler**'s **Sign In** on the device in use. Other devices stay signed in.
_Avoid_: Log out, logout

**Verify Email**:
Proving that a **Traveler** owns the email address they Signed Up with, by opening the **Verification Link** sent to it. A Traveler who has done it is Verified; until then they are Unverified, and the app can't be used.
_Avoid_: Confirm, validate, activate

**Verification Link**:
The single-use link emailed to a **Traveler** for **Verify Email**. It is valid for 24 hours, and sending a new one makes the earlier ones invalid.
_Avoid_: Token, magic link, confirmation link

### AI

**AI Provider**:
A company whose AI models the app can use on a **Traveler**'s behalf: Anthropic, Google or OpenAI.
_Avoid_: Vendor, LLM, model, backend

**AI Connection**:
The link between a **Traveler** and one **AI Provider** account they own. The Traveler's own usage pays for the AI work on their **Captures**.
_Avoid_: API key, token, credentials, account, integration

### Identification

**Identification**:
The step that decides what a **Traveler**'s photo shows. It always ends in exactly one of three outcomes: **Identified**, **Unidentified** or **Unsupported**.
_Avoid_: Recognition, detection, classification, analysis

**Identified**:
The **Identification** outcome where both the **Sight Kind** and the specific **Sight** are known.
_Avoid_: Recognized, matched, found

**Unidentified**:
The **Identification** outcome where the photo shows a supported **Sight Kind** but the specific **Sight** is unknown. The **Traveler** gets only a general **Insight** that is a guess and says so: it is labeled as one, and its text opens by saying the app isn't sure what this is but what it looks like. It never invents a name or history.
_Avoid_: Unknown, partial match

**Unsupported**:
The **Identification** outcome where the photo shows nothing of a supported **Sight Kind**. The **Traveler** is told the app can't help with it.
_Avoid_: Rejected, invalid, not found

### Insight

**Insight**:
The text a **Traveler** gets about what their photo shows. It is always shown on screen, in one of two lengths: **Summary** or **Detailed**. An **Identified** **Sight**'s Insight is shared, so every Traveler who captures it gets the same one; an **Unidentified** **Capture**'s Insight belongs only to that Capture.
_Avoid_: Description, story, info, wiki, content, narration

**Summary**:
The short, default length of an **Insight**.
_Avoid_: Short version, overview, abstract

**Detailed**:
The longer length of an **Insight**. It is available only for an **Identified** **Sight** with a well-documented public record (such as a Wikipedia article) to draw on; otherwise the **Traveler** is not offered it.
_Avoid_: Full version, long version, deep dive

**Guide Language**:
The one language setting a **Traveler** can change at any time. It sets the language of **Insights**, of **Read Aloud**, and of the app itself, where the app's own text is in English for languages it hasn't been translated into. A shared **Insight** exists separately for each Guide Language.
_Avoid_: Locale, translation, language setting

**Read Aloud**:
Having the **Insight** on screen spoken word for word. The **Traveler** starts and stops it by hand, or it starts by itself when **Auto Read** is on.
_Avoid_: Voice guide, narration, audio guide, TTS, play

**Auto Read**:
A setting the **Traveler** turns on or off. When it is on, **Read Aloud** starts by itself whenever an **Insight** appears.
_Avoid_: Autoplay, auto speak, voice mode
