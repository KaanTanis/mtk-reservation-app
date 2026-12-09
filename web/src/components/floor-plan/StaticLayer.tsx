// All coordinates are in sketch pixels (viewBox 0 0 857 542).
const FONT = 'ui-sans-serif, system-ui, sans-serif'

export default function StaticLayer() {
  return (
    <g aria-hidden="true" pointerEvents="none">
      <rect x={0} y={0} width={857} height={542} fill="#f5f0e8" />

      <rect x={197} y={335} width={660} height={207} fill="#d6d3d1" />
      <text
        x={527}
        y={438}
        fill="#57534e"
        fontSize={16}
        fontFamily={FONT}
        textAnchor="middle"
        dominantBaseline="middle"
      >
        Mutfak · Servis · WC
      </text>

      <rect x={285} y={4} width={117} height={52} fill="#1e3a5f" />
      <text
        x={343.5}
        y={30}
        fill="#ffffff"
        fontSize={13}
        fontWeight={600}
        fontFamily={FONT}
        textAnchor="middle"
        dominantBaseline="middle"
      >
        SAHNE
      </text>

      <rect x={430} y={337} width={227} height={27} fill="#c2410c" />
      <text
        x={543.5}
        y={350.5}
        fill="#ffffff"
        fontSize={13}
        fontWeight={600}
        fontFamily={FONT}
        textAnchor="middle"
        dominantBaseline="middle"
      >
        BAR
      </text>

      <circle cx={460} cy={143} r={10} fill="#292524" />
      <circle cx={675} cy={146} r={10} fill="#292524" />
      <circle cx={466} cy={282} r={10} fill="#292524" />
      <rect x={0} y={238} width={14} height={25} fill="#292524" />
    </g>
  )
}
