/** Une ligne d'un réglage : son nom et sa valeur, dans une liste `dl`. */
export function Row({
  label,
  value,
  mono = false,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-iron-300">{label}</dt>
      {/* Une adresse ou un hôte se coupe n'importe où ; une phrase, entre les mots. */}
      <dd className={`mt-0.5 text-iron-100 ${mono ? 'break-all font-mono' : 'break-words'}`}>
        {value}
      </dd>
    </div>
  );
}
