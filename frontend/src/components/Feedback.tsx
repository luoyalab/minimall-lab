type FeedbackType = "info" | "success" | "error";

type Props = {
  message: string;
  type?: FeedbackType;
};

export default function Feedback({ message, type = "info" }: Props) {
  if (!message) return null;
  return <p className={`tip tip-${type}`}>{message}</p>;
}
