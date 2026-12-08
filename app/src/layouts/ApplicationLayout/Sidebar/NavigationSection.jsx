import React, { useId, useState } from 'react';
import { Icon } from '~/components/navigation/ProductNavigation.jsx';
import styles from './Sidebar.module.css';

export default function NavigationSection({label, children, action, initiallyOpen=true}) {
    const [open,setOpen]=useState(initiallyOpen);
    const id=useId();
    return <section className={styles.section}>
        <div className={styles.sectionHeader}>
            <button type="button" className={styles.sectionToggle} aria-expanded={open} aria-controls={id} onClick={()=>setOpen(v=>!v)}>
                <Icon name={open?'down':'chevron'}/><span>{label}</span>
            </button>
            {action}
        </div>
        <div id={id} hidden={!open} className={styles.sectionItems}>{children}</div>
    </section>;
}
