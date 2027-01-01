declare module '@svg-maps/france.departments' {
  export interface SvgMapLocation {
    id: string;
    name: string;
    path: string;
  }
  export interface SvgMapDefinition {
    label: string;
    viewBox: string;
    locations: SvgMapLocation[];
  }
  const franceDepartments: SvgMapDefinition;
  export default franceDepartments;
}
