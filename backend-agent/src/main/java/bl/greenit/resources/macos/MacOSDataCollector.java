package bl.greenit.resources.macos;

import bl.greenit.resources.common.IResourceDemandDataCollector;
import bl.greenit.resources.common.NativeFacade;
import bl.greenit.resources.common.CommonResourceDemandDataCollector;

/**
 * An {@link IResourceDemandDataCollector
 * IResourceDemandDataCollector} which retrieves resource demands on Mac
 * systems.
 */
public class MacOSDataCollector extends CommonResourceDemandDataCollector {
    @Override
    protected long getPlatformSpecificThreadCpuTime() {
        return NativeFacade.getCurrentThreadCpuTime();
    }
}
