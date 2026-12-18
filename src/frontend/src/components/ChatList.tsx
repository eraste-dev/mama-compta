/** « Conversations » du tiroir : reprendre, épingler, renommer, supprimer (FR-039). */
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { CHATS } from "../constants/texts";
import { useChats } from "../hooks/useChats";
import type { ChatSummary } from "../types/api";
import { ChatRow } from "./ChatRow";
import { DeleteDialog, RenameDialog } from "./ChatDialogs";

interface Props {
  activeId: string;
  onOpen: (id: string) => void;
  /** Appelé avant la suppression : la discussion affichée se referme proprement (question en attente refusée). */
  onBeforeDelete: (id: string) => Promise<void>;
}

type Pending = { kind: "rename" | "delete"; chat: ChatSummary } | null;

export function ChatList({ activeId, onOpen, onBeforeDelete }: Props) {
  const { chats, isError, change, remove } = useChats();
  const [pending, setPending] = useState<Pending>(null);
  const close = () => {
    setPending(null);
    change.reset();
    remove.reset();
  };
  const confirmDelete = async (id: string) => {
    await onBeforeDelete(id);
    remove.mutate(id, { onSuccess: close });
  };

  return (
    <>
      <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, pt: 4, pb: 1 }}>{CHATS.title}</Typography>
      {!chats.length && (
        <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, py: 1 }}>
          {isError ? CHATS.loadError : CHATS.none}
        </Typography>
      )}
      {chats.map((chat) => (
        <ChatRow key={chat.id} chat={chat} isSelected={chat.id === activeId} onOpen={() => onOpen(chat.id)}
          onPin={() => change.mutate({ id: chat.id, pinned: !chat.pinned })}
          onRename={() => setPending({ kind: "rename", chat })}
          onDelete={() => setPending({ kind: "delete", chat })} />
      ))}
      {pending?.kind === "rename" && (
        <RenameDialog initial={pending.chat.title} hasFailed={change.isError} onClose={close}
          onSave={(title) => change.mutate({ id: pending.chat.id, title }, { onSuccess: close })} />
      )}
      {pending?.kind === "delete" && (
        <DeleteDialog title={pending.chat.title} hasFailed={remove.isError} onClose={close}
          onConfirm={() => void confirmDelete(pending.chat.id)} />
      )}
    </>
  );
}
